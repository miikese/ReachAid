package platform

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"net/http/httptest"
	"os"
	"reachaid/api/internal/auth"
	"reachaid/api/migrations"
	"strings"
	"sync"
	"testing"
)

func TestIntegration(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("Set TEST_DATABASE_URL to an isolated PostGIS test database")
	}
	if !strings.Contains(url, "reachaid_test") {
		t.Fatal("Refusing to run destructive fixture setup outside reachaid_test")
	}
	ctx := context.Background()
	db, e := pgxpool.New(ctx, url)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	_, e = db.Exec(ctx, "DROP SCHEMA public CASCADE; CREATE SCHEMA public")
	if e != nil {
		t.Fatal(e)
	}
	if e = migrations.Apply(ctx, db); e != nil {
		t.Fatal(e)
	}
	if e = migrations.Apply(ctx, db); e != nil {
		t.Fatal("idempotent migrations", e)
	}
	s := New(db, Config{Origin: "http://example.test", Env: "test", RateSecret: strings.Repeat("r", 40), FreshnessDays: 90})
	handler := s.Handler()
	cookie, csrf := "", ""
	call := func(method, path string, body any, withAuth bool) (int, map[string]any, *httptest.ResponseRecorder) {
		var raw string
		if body != nil {
			b, _ := json.Marshal(body)
			raw = string(b)
		}
		r := httptest.NewRequest(method, "http://example.test/api/v1/"+path, strings.NewReader(raw))
		r.RemoteAddr = "127.0.0.1:1234"
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", "http://example.test")
		r.Header.Set("X-ReachAid-Request", "1")
		if withAuth {
			r.Header.Set("Cookie", cookie)
			r.Header.Set("X-CSRF-Token", csrf)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		d := map[string]any{}
		json.Unmarshal(w.Body.Bytes(), &d)
		return w.Code, d, w
	}
	password := "integration fixture passphrase"
	status, _, w := call("POST", "auth/register", map[string]any{"email": "member@example.test", "name": "Fixture user", "password": password, "consent": true}, false)
	if status != 201 {
		t.Fatalf("register %d %s", status, w.Body)
	}
	cookie = w.Result().Cookies()[0].Name + "=" + w.Result().Cookies()[0].Value
	_, me, _ := call("GET", "auth/me", nil, true)
	u := me["user"].(map[string]any)
	csrf = u["csrf"].(string)
	uid := u["id"].(string)
	for _, path := range []string{"admin/overview", "admin/users", "admin/verification-requests", "admin/listing-reports", "admin/audit-logs"} {
		if status, _, _ = call("GET", path, nil, true); status != 403 {
			t.Fatalf("member access %s %d", path, status)
		}
	}
	if status, _, _ = call("POST", "provider/organizations", map[string]string{"name": "Fixture Org", "description": "A fictional test organisation", "website": "https://example.test"}, true); status != 403 {
		t.Fatal("unverified email must not represent organisation")
	}
	db.Exec(ctx, "UPDATE users SET email_verified=true WHERE id=$1", uid)
	status, d, _ := call("POST", "provider/organizations", map[string]string{"name": "Fixture Org", "description": "A fictional test organisation", "website": "https://example.test"}, true)
	if status != 201 {
		t.Fatalf("organisation %d %v", status, d)
	}
	org := d["id"].(string)
	status, d, _ = call("POST", "provider/services", map[string]any{"organization_id": org, "name": "Fixture healthcare", "description": "Fictional healthcare description for integration tests.", "category": "healthcare", "country": "NG", "state": "Benue", "city": "Otukpo", "latitude": 7.192, "longitude": 8.132, "cost": "free", "hours": map[string]string{}, "accessibility": []string{"step-free"}}, true)
	if status != 201 {
		t.Fatalf("service %d %v", status, d)
	}
	service := d["id"].(string)
	if status, _, _ = call("GET", "services/"+service, nil, false); status != 404 {
		t.Fatal("draft service leaked")
	}
	status, d, _ = call("POST", "provider/verification-requests", map[string]string{"service_id": service, "source_category": "Test public register", "evidence_url": "https://example.test/evidence", "private_note": "Restricted evidence note should never be public."}, true)
	if status != 201 {
		t.Fatalf("verification %d %v", status, d)
	}
	review := d["id"].(string)
	db.Exec(ctx, "UPDATE users SET role='verification_officer' WHERE id=$1", uid)
	_, _, w = call("POST", "auth/login", map[string]string{"email": "member@example.test", "password": password}, false)
	cookie = w.Result().Cookies()[0].Name + "=" + w.Result().Cookies()[0].Value
	_, me, _ = call("GET", "auth/me", nil, true)
	csrf = me["user"].(map[string]any)["csrf"].(string)
	status, _, _ = call("POST", "admin/verification-requests/"+review+"/decision", map[string]any{"decision": "approved", "reason": "Independent source review completed for test.", "independently_checked": true, "confirmed_fields": []string{"services", "fees"}}, true)
	if status != 409 {
		t.Fatal("self approval must be denied", status)
	}
	db.Exec(ctx, "DELETE FROM organization_memberships WHERE user_id=$1", uid)
	var provider string
	db.QueryRow(ctx, "INSERT INTO users(email,name,password_hash) VALUES('provider@example.test','Other provider',$1) RETURNING id::text", auth.Hash(password)).Scan(&provider)
	db.Exec(ctx, "UPDATE verification_requests SET submitted_by=$2 WHERE id=$1", review, provider)
	// A creator remains conflicted after membership removal. Use a genuinely independent reviewer.
	var reviewer string
	if e = db.QueryRow(ctx, "INSERT INTO users(email,name,password_hash,role,email_verified)VALUES('independent@example.test','Independent reviewer',$1,'verification_officer',true)RETURNING id::text", auth.Hash(password)).Scan(&reviewer); e != nil {
		t.Fatal(e)
	}
	status, _, w = call("POST", "auth/login", map[string]string{"email": "independent@example.test", "password": password}, false)
	if status != 200 {
		t.Fatalf("independent login %d %s", status, w.Body)
	}
	cookie = w.Result().Cookies()[0].Name + "=" + w.Result().Cookies()[0].Value
	_, me, _ = call("GET", "auth/me", nil, true)
	csrf = me["user"].(map[string]any)["csrf"].(string)
	uid = reviewer
	status, d, _ = call("POST", "admin/verification-requests/"+review+"/decision", map[string]any{"decision": "approved", "reason": "Independent source review completed for test.", "independently_checked": true, "confirmed_fields": []string{"services", "fees"}}, true)
	if status != 200 {
		t.Fatalf("decision %d %v", status, d)
	}
	status, d, w = call("GET", "services/"+service, nil, false)
	if status != 200 || d["trust_status"] != "verified" || strings.Contains(w.Body.String(), "Restricted evidence") {
		t.Fatalf("public passport/evidence isolation %d %v", status, d)
	}
	status, d, _ = call("GET", "search/services?category=healthcare&lat=7.192&lng=8.132&radius_km=5&cost=free", nil, false)
	if status != 200 || d["total"] != float64(1) {
		t.Fatalf("PostGIS filtering %d %v", status, d)
	}
	for _, q := range []string{"limit=99999", "lat=NaN&lng=8&radius_km=5", "offset=-1"} {
		if status, _, _ = call("GET", "services?"+q, nil, false); status != 400 {
			t.Fatal("unbounded query accepted", q, status)
		}
	}
	status, d, _ = call("GET", "services?q=%27%3B%20DROP%20TABLE%20users%3B--", nil, false)
	if status != 200 || d["total"] != float64(0) {
		t.Fatal("parameterized search", status)
	}
	if status, _, _ = call("PATCH", "provider/services/"+service, map[string]any{"name": "Unauthorized changed name", "description": "An unauthorized modification to another organisation.", "version": 2}, true); status != 403 {
		t.Fatal("cross-organisation mutation", status)
	}
	report := map[string]string{"service_id": service, "category": "phone", "description": "The listed phone needs confirmation."}
	status, _, _ = call("POST", "listing-reports", report, false)
	if status != 202 {
		t.Fatal("guest report", status)
	}
	call("POST", "listing-reports", report, false)
	var count int
	db.QueryRow(ctx, "SELECT count(*) FROM listing_reports WHERE service_id=$1", service).Scan(&count)
	if count != 1 {
		t.Fatal("duplicate report counted twice")
	}
	// Append-only audit enforcement is independent of HTTP authorization.
	if _, e = db.Exec(ctx, "UPDATE audit_logs SET reason='tampered'"); e == nil {
		t.Fatal("audit history can be altered")
	}
	r := httptest.NewRequest("POST", "http://example.test/api/v1/auth/login", strings.NewReader(`{}`))
	r.Header.Set("Origin", "https://evil.test")
	r.Header.Set("X-ReachAid-Request", "1")
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal("cross-origin login accepted")
	}
	oldCSRF := csrf
	csrf = "forged"
	status, _, _ = call("POST", "auth/logout", map[string]string{}, true)
	if status != 403 {
		t.Fatal("CSRF forgery accepted")
	}
	csrf = oldCSRF
	db.Exec(ctx, "UPDATE sessions SET expires_at=now()-interval '1 second' WHERE user_id=$1", uid)
	status, _, _ = call("GET", "users/me", nil, true)
	if status != 401 {
		t.Fatal("expired session accepted")
	}
	// Production sees no demo content even when a visitor adds a demo query flag.
	db.Exec(ctx, "UPDATE services SET is_demo=true WHERE id=$1", service)
	status, d, _ = call("GET", "services?demo=true", nil, false)
	if status != 200 || d["total"] != float64(0) {
		t.Fatal("demo data leaked to normal directory")
	}
	var wait sync.WaitGroup
	for i := 0; i < 2; i++ {
		wait.Add(1)
		go func(i int) {
			defer wait.Done()
			_, err := db.Exec(ctx, "INSERT INTO saved_services(user_id,service_id)VALUES($1,$2)ON CONFLICT DO NOTHING", uid, service)
			if err != nil {
				t.Error(fmt.Sprint(err))
			}
		}(i)
	}
	wait.Wait()
	db.QueryRow(ctx, "SELECT count(*) FROM saved_services WHERE user_id=$1", uid).Scan(&count)
	if count != 1 {
		t.Fatal("concurrent bookmark duplicates")
	}
}
