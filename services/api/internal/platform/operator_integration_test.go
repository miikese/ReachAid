package platform

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"reachaid/api/internal/auth"
	"reachaid/api/migrations"
)

func TestOperatorBootstrapAndPasswordChange(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("Set isolated TEST_DATABASE_URL")
	}
	if !strings.Contains(databaseURL, "reachaid_test") {
		t.Fatal("isolated database required")
	}
	ctx := context.Background()
	db, e := pgxpool.New(ctx, databaseURL)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if _, e = db.Exec(ctx, "DROP SCHEMA public CASCADE;CREATE SCHEMA public"); e != nil {
		t.Fatal(e)
	}
	if e = migrations.Apply(ctx, db); e != nil {
		t.Fatal(e)
	}
	temporary, permanent := "Temp1234!", "A unique permanent operator passphrase"
	address := "temporary-operator@example.test"
	if _, e = BootstrapOperator(ctx, db, address, temporary, false); e == nil {
		t.Fatal("short permanent password accepted")
	}
	if _, e = BootstrapOperator(ctx, db, "invalid", permanent, false); e == nil {
		t.Fatal("invalid address accepted")
	}
	if _, e = BootstrapOperator(ctx, db, address, strings.Repeat("p", 129), true); e == nil {
		t.Fatal("oversized password accepted")
	}
	if created, e := BootstrapOperator(ctx, db, address, temporary, true); e != nil || !created {
		t.Fatal("initial bootstrap", created, e)
	}
	var hash string
	var pending bool
	if e = db.QueryRow(ctx, "SELECT password_hash,password_change_required FROM users WHERE email=$1", address).Scan(&hash, &pending); e != nil {
		t.Fatal(e)
	}
	if hash == temporary || !auth.Verify(temporary, hash) || !pending {
		t.Fatal("initial password was not hashed and marked for recommendation")
	}
	s := New(db, Config{Env: "test", Origin: "http://example.test", RateSecret: strings.Repeat("r", 40), FreshnessDays: 90})
	browser, other := &testBrowser{ip: 41}, &testBrowser{ip: 42}
	call := func(b *testBrowser, method, path string, data any, want int) map[string]any {
		t.Helper()
		raw, _ := json.Marshal(data)
		r := httptest.NewRequest(method, "http://example.test/api/v1/"+path, strings.NewReader(string(raw)))
		r.RemoteAddr = "192.0.2.41:1234"
		r.Header.Set("Origin", s.Config.Origin)
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-ReachAid-Request", "1")
		r.Header.Set("Cookie", b.cookie)
		r.Header.Set("X-CSRF-Token", b.csrf)
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s: want %d got %d %s", method, path, want, w.Code, w.Body)
		}
		for _, c := range w.Result().Cookies() {
			if c.Name == "reachaid_session" {
				if c.MaxAge < 0 {
					b.cookie = ""
				} else {
					b.cookie = c.Name + "=" + c.Value
				}
			}
		}
		result := map[string]any{}
		if e = json.Unmarshal(w.Body.Bytes(), &result); e != nil {
			t.Fatal(e)
		}
		return result
	}
	for _, b := range []*testBrowser{browser, other} {
		call(b, "POST", "auth/login", map[string]string{"email": address, "password": temporary}, 200)
		b.csrf = call(b, "GET", "auth/me", nil, 200)["user"].(map[string]any)["csrf"].(string)
	}
	status := call(browser, "GET", "auth/security", nil, 200)
	if status["password_change_required"] != false || status["password_change_recommended"] != true || status["is_operator"] != true {
		t.Fatal("missing onboarding state")
	}
	call(browser, "GET", "admin/overview", nil, 200)
	call(browser, "GET", "provider/organizations", nil, 200)
	// An initial password does not block enrollment; live administration still
	// requires MFA regardless of whether the account holder changes it.
	s.Config.Env = "staging"
	s.Config.ReleaseState = "staging"
	call(browser, "GET", "services", nil, 200)
	call(browser, "GET", "admin/overview", nil, 403)
	call(browser, "POST", "auth/mfa/setup", map[string]string{"password": temporary}, 200)
	call(browser, "POST", "auth/password/keep", map[string]string{}, 200)
	if e = db.QueryRow(ctx, "SELECT password_hash,password_change_required FROM users WHERE email=$1", address).Scan(&hash, &pending); e != nil || !auth.Verify(temporary, hash) || pending {
		t.Fatal("keeping current password modified the credential or failed to dismiss advice", e)
	}
	if call(other, "GET", "auth/me", nil, 200)["user"] == nil {
		t.Fatal("keeping current password revoked another session")
	}
	if call(browser, "GET", "auth/security", nil, 200)["password_change_recommended"] != false {
		t.Fatal("password recommendation was not dismissed")
	}
	call(browser, "GET", "admin/overview", nil, 403)
	if _, e = db.Exec(ctx, "DELETE FROM user_mfa WHERE user_id=(SELECT id FROM users WHERE email=$1)", address); e != nil {
		t.Fatal(e)
	}
	s.Config.Env = "test"
	resetToken := auth.Token()
	if _, e = db.Exec(ctx, "INSERT INTO verification_tokens(id,user_id,purpose,expires_at) SELECT $1,id,'reset',now()+interval '1 hour' FROM users WHERE email=$2", digest(resetToken), address); e != nil {
		t.Fatal(e)
	}
	call(browser, "POST", "auth/password/reset", map[string]string{"token": resetToken, "password": "shorterpass12"}, 400)
	// An enrolled second factor cannot be bypassed through password replacement.
	sealed, e := auth.Seal(s.mfaKey(), auth.MFASecret())
	if e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec(ctx, "INSERT INTO user_mfa(user_id,secret_ciphertext,enabled)SELECT id,$1,true FROM users WHERE email=$2", sealed, address); e != nil {
		t.Fatal(e)
	}
	call(browser, "POST", "auth/password/change", map[string]string{"password": temporary, "new_password": permanent}, 403)
	if _, e = db.Exec(ctx, "DELETE FROM user_mfa WHERE user_id=(SELECT id FROM users WHERE email=$1)", address); e != nil {
		t.Fatal(e)
	}
	call(browser, "POST", "auth/password/change", map[string]string{"password": temporary, "new_password": "still too short"}, 400)
	call(browser, "POST", "auth/password/change", map[string]string{"password": "wrong", "new_password": permanent}, 401)
	csrf := browser.csrf
	browser.csrf = "wrong"
	call(browser, "POST", "auth/password/change", map[string]string{"password": temporary, "new_password": permanent}, 403)
	browser.csrf = csrf
	call(browser, "POST", "auth/password/change", map[string]string{"password": temporary, "new_password": permanent}, 200)
	var resets int
	if e = db.QueryRow(ctx, "SELECT count(*) FROM verification_tokens WHERE id=$1", digest(resetToken)).Scan(&resets); e != nil || resets != 0 {
		t.Fatal("reset token survived password change", resets, e)
	}
	if call(other, "GET", "auth/me", nil, 200)["user"] != nil {
		t.Fatal("another device survived password change")
	}
	if created, e := BootstrapOperator(ctx, db, address, temporary, true); e != nil || created {
		t.Fatal("repeat bootstrap", created, e)
	}
	if e = db.QueryRow(ctx, "SELECT password_hash,password_change_required FROM users WHERE email=$1", address).Scan(&hash, &pending); e != nil {
		t.Fatal(e)
	}
	if !auth.Verify(permanent, hash) || pending {
		t.Fatal("bootstrap reset an existing password or onboarding state")
	}
	call(browser, "POST", "auth/login", map[string]string{"email": address, "password": temporary}, 401)
	call(browser, "POST", "auth/login", map[string]string{"email": address, "password": permanent}, 200)
	browser.csrf = call(browser, "GET", "auth/me", nil, 200)["user"].(map[string]any)["csrf"].(string)
	call(browser, "GET", "admin/overview", nil, 200)
	// Hosted operators still need MFA after an optional password change.
	s.Config.Env = "staging"
	s.Config.ReleaseState = "staging"
	call(browser, "GET", "admin/overview", nil, 403)
	if call(browser, "GET", "auth/security", nil, 200)["mfa_required"] != true {
		t.Fatal("hosted MFA bypassed")
	}
	// Concurrent reauthentication cannot recreate a revoked session after a
	// password change, regardless of which request acquires the user lock first.
	s.Config.Env = "test"
	call(other, "POST", "auth/login", map[string]string{"email": address, "password": permanent}, 200)
	other.csrf = call(other, "GET", "auth/me", nil, 200)["user"].(map[string]any)["csrf"].(string)
	start := make(chan struct{})
	type outcome struct {
		path   string
		status int
	}
	results := make(chan outcome, 2)
	for _, item := range []struct {
		b    *testBrowser
		path string
		data map[string]string
	}{
		{browser, "auth/password/change", map[string]string{"password": permanent, "new_password": permanent + " replaced"}},
		{other, "auth/reauthenticate", map[string]string{"password": permanent}},
	} {
		go func(b *testBrowser, path string, data map[string]string) {
			<-start
			raw, _ := json.Marshal(data)
			r := httptest.NewRequest("POST", "http://example.test/api/v1/"+path, strings.NewReader(string(raw)))
			r.RemoteAddr = "192.0.2.42:1234"
			r.Header.Set("Origin", s.Config.Origin)
			r.Header.Set("Content-Type", "application/json")
			r.Header.Set("X-ReachAid-Request", "1")
			r.Header.Set("Cookie", b.cookie)
			r.Header.Set("X-CSRF-Token", b.csrf)
			w := httptest.NewRecorder()
			s.Handler().ServeHTTP(w, r)
			results <- outcome{path, w.Code}
		}(item.b, item.path, item.data)
	}
	close(start)
	for range 2 {
		result := <-results
		if result.path == "auth/password/change" && result.status != 200 {
			t.Fatal("concurrent password change", result.status)
		}
		if result.path == "auth/reauthenticate" && result.status != 200 && result.status != 401 {
			t.Fatal("concurrent reauthentication", result.status)
		}
	}
	var sessions int
	if e = db.QueryRow(ctx, "SELECT count(*) FROM sessions s JOIN users u ON u.id=s.user_id WHERE u.email=$1", address).Scan(&sessions); e != nil || sessions != 0 {
		t.Fatal("revoked session recreated", sessions, e)
	}
}
