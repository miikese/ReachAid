package platform

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"reachaid/api/internal/auth"
	"reachaid/api/migrations"
)

func TestStaffAndPrivateComplaints(t *testing.T) {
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
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, e := db.Exec(ctx, sql, args...); e != nil {
			t.Fatal(sql, e)
		}
	}
	exec("DROP SCHEMA public CASCADE;CREATE SCHEMA public")
	// Upgrade preserves the already provisioned owner's exact ID and password hash.
	for _, name := range []string{"001_foundation.sql", "002_production_workflows.sql", "003_operator_onboarding.sql"} {
		raw, e := migrations.Files.ReadFile(name)
		if e != nil {
			t.Fatal(e)
		}
		exec(string(raw))
		if name == "001_foundation.sql" {
			exec("ALTER TABLE schema_migrations ADD COLUMN checksum text")
		}
		exec("INSERT INTO schema_migrations(version)VALUES($1)", name)
	}
	password := "isolated casework fixture passphrase"
	hash := auth.Hash(password)
	var ownerID string
	if e = db.QueryRow(ctx, "INSERT INTO users(email,name,password_hash,role,email_verified,password_change_required)VALUES('owner-casework@example.test','Fixture owner',$1,'super_admin',true,true) RETURNING id::text", hash).Scan(&ownerID); e != nil {
		t.Fatal(e)
	}
	if e = migrations.Apply(ctx, db); e != nil {
		t.Fatal(e)
	}
	if e = migrations.Apply(ctx, db); e != nil {
		t.Fatal("idempotent migration", e)
	}
	var storedHash string
	if e = db.QueryRow(ctx, "SELECT password_hash FROM users WHERE id=$1", ownerID).Scan(&storedHash); e != nil || hash != storedHash {
		t.Fatal("owner credentials changed", e)
	}
	if _, e = BootstrapOperator(ctx, db, "another-owner@example.test", password, false); e == nil {
		t.Fatal("reusable bootstrap elevated another owner")
	}
	s := New(db, Config{Env: "test", Origin: "http://example.test", RateSecret: strings.Repeat("c", 40), FreshnessDays: 90})
	handler := s.Handler()
	callRaw := func(b *testBrowser, method, path string, data any) (int, map[string]any) {
		raw, _ := json.Marshal(data)
		r := httptest.NewRequest(method, "http://example.test/api/v1/"+path, strings.NewReader(string(raw)))
		r.RemoteAddr = fmt.Sprintf("192.0.2.%d:1234", b.ip)
		r.Header.Set("Origin", s.Config.Origin)
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-ReachAid-Request", "1")
		r.Header.Set("Cookie", b.cookie)
		r.Header.Set("X-CSRF-Token", b.csrf)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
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
		if e := json.Unmarshal(w.Body.Bytes(), &result); e != nil {
			t.Error(e)
		}
		return w.Code, result
	}
	call := func(b *testBrowser, method, path string, data any, want int) map[string]any {
		t.Helper()
		status, result := callRaw(b, method, path, data)
		if status != want {
			t.Fatalf("%s %s want %d got %d: %v", method, path, want, status, result)
		}
		return result
	}
	refresh := func(b *testBrowser) string {
		t.Helper()
		u := call(b, "GET", "auth/me", nil, 200)["user"].(map[string]any)
		b.csrf = u["csrf"].(string)
		return u["id"].(string)
	}
	login := func(b *testBrowser, email string) {
		t.Helper()
		call(b, "POST", "auth/login", map[string]string{"email": email, "password": password}, 200)
		refresh(b)
	}
	enroll := func(b *testBrowser) {
		t.Helper()
		id := refresh(b)
		secret := auth.MFASecret()
		sealed, e := auth.Seal(s.mfaKey(), secret)
		if e != nil {
			t.Fatal(e)
		}
		exec("INSERT INTO user_mfa(user_id,secret_ciphertext,enabled)VALUES($1,$2,true)ON CONFLICT(user_id)DO UPDATE SET enabled=true", id, sealed)
		exec("UPDATE sessions SET mfa_authenticated=true WHERE user_id=$1", id)
	}
	makeUser := func(email, role string, ip int) *testBrowser {
		t.Helper()
		exec("INSERT INTO users(email,name,password_hash,role,email_verified)VALUES($1,'Casework fixture',$2,$3,true)", email, hash, role)
		b := &testBrowser{ip: ip}
		login(b, email)
		return b
	}
	owner := &testBrowser{ip: 71}
	login(owner, "owner-casework@example.test")
	enroll(owner)
	admin := makeUser("assigned-casework@example.test", "admin", 72)
	adminID := refresh(admin)
	enroll(admin)
	unrelated := makeUser("unrelated-casework@example.test", "admin", 73)
	enroll(unrelated)
	citizen := makeUser("citizen-casework@example.test", "user", 74)
	stranger := makeUser("stranger-casework@example.test", "user", 75)
	call(citizen, "GET", "super-admin/overview", nil, 403)
	call(admin, "GET", "super-admin/admins", nil, 403)
	call(admin, "GET", "admin/audit-logs", nil, 403)
	complaint := map[string]any{"title": "Fictional water access concern", "category": "water-sanitation", "description": "Private fixture description that must never be shown to another resident.", "location": "Otukpo", "consent": true, "idempotency_key": "10000000-0000-4000-8000-000000000001"}
	received := call(citizen, "POST", "complaints", complaint, 201)
	id := received["id"].(string)
	duplicate := call(citizen, "POST", "complaints", complaint, 200)
	if duplicate["id"] != id {
		t.Fatal("accidental duplicate created")
	}
	complaint["title"] = "A materially different private complaint"
	call(citizen, "POST", "complaints", complaint, 409)
	if len(call(stranger, "GET", "complaints/mine", nil, 200)["items"].([]any)) != 0 {
		t.Fatal("private case leaked in another inbox")
	}
	call(stranger, "GET", "complaints/"+id, nil, 404)
	call(stranger, "POST", "complaints/"+id+"/messages", map[string]any{"body": "Unauthorized response", "version": 1}, 404)
	call(admin, "GET", "admin/complaints/"+id+"?purpose=Investigating+assigned+community+case", nil, 404)
	call(owner, "GET", "super-admin/complaints/"+id, nil, 400)
	call(owner, "GET", "super-admin/complaints/"+id+"?purpose=Reviewing+case+assignment+and+oversight", nil, 200)
	call(owner, "POST", "super-admin/complaints/"+id+"/assign", map[string]any{"assigned_to": adminID, "priority": "high", "reason": "Assigning an independent authorized caseworker.", "version": 1}, 200)
	if len(call(admin, "GET", "admin/complaints", nil, 200)["items"].([]any)) != 1 {
		t.Fatal("assigned queue missing")
	}
	if len(call(unrelated, "GET", "admin/complaints", nil, 200)["items"].([]any)) != 0 {
		t.Fatal("unrelated administrator queue leaked")
	}
	call(unrelated, "GET", "admin/complaints/"+id+"?purpose=Attempting+unrelated+case+access", nil, 404)
	call(admin, "PATCH", "admin/complaints/"+id+"/status", map[string]any{"status": "CLOSED", "reason": "Attempt an invalid state jump for validation.", "version": 2}, 409)
	call(admin, "POST", "admin/complaints/"+id+"/notes", map[string]any{"body": "Secret internal investigation note.", "version": 2}, 200)
	// A scope change must immediately remove old assignments from every read path.
	var scopeRequest string
	if e = db.QueryRow(ctx, "INSERT INTO staff_requests(name,email,role,reason,status)VALUES('Scope fixture','scope-fixture@example.test','admin','Isolated approved scope fixture for authorization testing.','ACTIVE')RETURNING id::text").Scan(&scopeRequest); e != nil {
		t.Fatal(e)
	}
	exec("INSERT INTO staff_scopes(user_id,scope,request_id)VALUES($1,'{\"category\":\"healthcare\"}',$2)", adminID, scopeRequest)
	call(admin, "GET", "admin/complaints/"+id+"?purpose=Checking+current+case+scope+authorization", nil, 404)
	if len(call(admin, "GET", "admin/complaints", nil, 200)["items"].([]any)) != 0 {
		t.Fatal("assignment survived incompatible scope change")
	}
	exec("DELETE FROM staff_scopes WHERE user_id=$1", adminID)
	personal := call(citizen, "GET", "complaints/"+id, nil, 200)
	if len(personal["messages"].([]any)) != 0 {
		t.Fatal("internal note leaked")
	}
	exported, _ := json.Marshal(call(citizen, "GET", "users/me/export", nil, 200))
	if strings.Contains(string(exported), "Secret internal") {
		t.Fatal("internal note leaked through account export")
	}
	call(admin, "PATCH", "admin/complaints/"+id+"/status", map[string]any{"status": "IN_PROGRESS", "reason": "The assigned caseworker has started reviewing the concern.", "version": 2}, 409)
	call(admin, "PATCH", "admin/complaints/"+id+"/status", map[string]any{"status": "IN_PROGRESS", "reason": "The assigned caseworker has started reviewing the concern.", "version": 3}, 200)
	call(admin, "POST", "admin/complaints/"+id+"/messages", map[string]any{"body": "Please clarify the affected area so we can investigate.", "version": 4}, 200)
	call(admin, "PATCH", "admin/complaints/"+id+"/status", map[string]any{"status": "AWAITING_USER", "reason": "Additional information requested from the complainant.", "version": 5}, 200)
	call(citizen, "POST", "complaints/"+id+"/messages", map[string]any{"body": "The affected area is described in this fixture reply.", "version": 6}, 200)
	call(admin, "POST", "admin/complaints/"+id+"/escalate", map[string]any{"reason": "Independent oversight is needed for this fictional case.", "version": 7}, 200)
	call(admin, "PATCH", "admin/complaints/"+id+"/status", map[string]any{"status": "UNDER_REVIEW", "reason": "Ordinary administrators cannot bypass escalated review.", "version": 8}, 409)
	call(owner, "PATCH", "super-admin/complaints/"+id+"/status", map[string]any{"status": "UNDER_REVIEW", "reason": "Oversight reviewed the escalation and returned it to casework.", "version": 8}, 200)
	call(admin, "PATCH", "admin/complaints/"+id+"/status", map[string]any{"status": "IN_PROGRESS", "reason": "Continuing the assigned investigation after oversight.", "version": 9}, 200)
	call(admin, "PATCH", "admin/complaints/"+id+"/status", map[string]any{"status": "RESOLVED", "reason": "Administrative review completed; real-world resolution is unconfirmed.", "version": 10}, 200)
	call(admin, "PATCH", "admin/complaints/"+id+"/status", map[string]any{"status": "CLOSED", "reason": "Closing the administrative case with a recorded decision.", "version": 11}, 200)
	call(admin, "POST", "admin/complaints/"+id+"/reopen", map[string]any{"reason": "Attempting a restricted reopen operation.", "version": 12}, 403)
	call(owner, "POST", "super-admin/complaints/"+id+"/reopen", map[string]any{"reason": "Reopening the case for a justified independent handling review.", "version": 12}, 200)
	call(citizen, "GET", "complaints/"+id+"/attachments", nil, 404)
	call(admin, "POST", "admin/account-requests", map[string]any{"name": "Unauthorized super", "email": "ordinary-promotion@example.test", "role": "super_admin", "reason": "Attempted unauthorized elevation by an ordinary administrator."}, 403)
	request := map[string]any{"name": "Recommended staff", "email": "recommended-casework@example.test", "role": "moderator", "reason": "Additional moderation capacity is requested for the pilot."}
	rid := call(admin, "POST", "admin/account-requests", request, 201)["id"].(string)
	call(admin, "POST", "admin/account-requests", request, 409)
	call(admin, "POST", "super-admin/account-requests/"+rid+"/decision", map[string]string{"decision": "APPROVED", "reason": "Attempting self approval from an unauthorized role."}, 403)
	call(owner, "POST", "super-admin/account-requests/"+rid+"/decision", map[string]string{"decision": "REJECTED", "reason": "The proposed staffing purpose needs separate review."}, 200)
	call(owner, "POST", "super-admin/account-requests/"+rid+"/decision", map[string]string{"decision": "APPROVED", "reason": "Rejected requests cannot become active invitations."}, 409)
	request["email"] = "clarified-casework@example.test"
	clarified := call(admin, "POST", "admin/account-requests", request, 201)["id"].(string)
	call(owner, "POST", "super-admin/account-requests/"+clarified+"/decision", map[string]string{"decision": "NEEDS_INFORMATION", "reason": "Clarify the geographic scope and the proposed staff purpose."}, 200)
	call(admin, "POST", "admin/account-requests/"+clarified+"/clarification", map[string]string{"reason": "The proposed account will moderate independent pilot listing reports."}, 200)
	call(owner, "POST", "super-admin/account-requests/"+clarified+"/decision", map[string]string{"decision": "APPROVED", "reason": "The clarified scope and staffing justification are independently approved."}, 200)
	call(owner, "POST", "super-admin/account-requests/"+clarified+"/decision", map[string]string{"decision": "REVOKED", "reason": "Revoke the unused fixture invitation and test lifecycle protections."}, 200)
	direct := map[string]any{"name": "Invited reviewer", "email": "invited-casework@example.test", "role": "verification_officer", "reason": "Independent provider verification capacity for the controlled pilot."}
	directID := call(owner, "POST", "super-admin/admin-invitations", direct, 201)["id"].(string)
	tokenFor := func(id string) string {
		t.Helper()
		var link string
		if e = db.QueryRow(ctx, "SELECT payload->>'url' FROM mail_outbox WHERE dedup_key=$1", "staff-invite/"+id).Scan(&link); e != nil {
			t.Fatal(e)
		}
		parsed, e := url.Parse(link)
		if e != nil {
			t.Fatal(e)
		}
		values, _ := url.ParseQuery(parsed.Fragment)
		return values.Get("token")
	}
	invitee := &testBrowser{ip: 76}
	token := tokenFor(directID)
	call(invitee, "POST", "auth/staff-invitations/claim", map[string]any{"token": token, "password": password, "policy": true}, 200)
	inviteeID := refresh(invitee)
	call(invitee, "POST", "auth/staff-invitations/claim", map[string]any{"token": token, "password": password, "policy": true}, 400)
	call(invitee, "POST", "users/me/staff-invitations/"+directID+"/activate", map[string]any{}, 403)
	enroll(invitee)
	call(invitee, "POST", "users/me/staff-invitations/"+directID+"/activate", map[string]any{}, 200)
	login(invitee, "invited-casework@example.test")
	if call(invitee, "GET", "auth/me", nil, 200)["user"].(map[string]any)["role"] != "verification_officer" {
		t.Fatal("approved role not activated")
	}
	var inviteHash string
	if e = db.QueryRow(ctx, "SELECT password_hash FROM users WHERE id=$1", inviteeID).Scan(&inviteHash); e != nil || !auth.Verify(password, inviteHash) {
		t.Fatal("invitee credentials changed", e)
	}
	// Concurrent requests race for the two remaining physical seats.
	type allocation struct {
		code int
		id   string
	}
	out := make(chan allocation, 3)
	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			b := *owner
			code, data := callRaw(&b, "POST", "super-admin/seat-requests", map[string]any{"name": "Prospective operator", "email": fmt.Sprintf("seat-%d@example.test", i), "role": "super_admin", "reason": "Independent platform oversight appointment for the pilot."})
			id, _ := data["id"].(string)
			out <- allocation{code, id}
		}(i)
	}
	wg.Wait()
	close(out)
	allocated := []string{}
	refused := 0
	for result := range out {
		if result.code == 201 {
			allocated = append(allocated, result.id)
		} else if result.code == 409 {
			refused++
		} else {
			t.Fatal("unexpected allocation response", result.code)
		}
	}
	if len(allocated) != 2 || refused != 1 {
		t.Fatal("concurrent reservations bypassed the ceiling", allocated, refused)
	}
	if _, e = db.Exec(ctx, "INSERT INTO users(email,name,password_hash,role,email_verified)VALUES('fourth-direct@example.test','Bypass attempt',$1,'super_admin',true)", hash); e == nil {
		t.Fatal("database allowed a fourth allocation")
	}
	for _, sql := range []string{"DELETE FROM users WHERE id=$1", "UPDATE users SET suspended=true WHERE id=$1", "UPDATE users SET role='user' WHERE id=$1"} {
		if _, e = db.Exec(ctx, sql, ownerID); e == nil {
			t.Fatal("last recoverable owner was removed", sql)
		}
	}
	// Owner appoints the second operator; the third then requires both reviewers.
	appoint := func(rid string, ip int) *testBrowser {
		t.Helper()
		b := &testBrowser{ip: ip}
		tok := tokenFor(rid)
		call(b, "POST", "auth/staff-invitations/claim", map[string]any{"token": tok, "password": password, "policy": true}, 200)
		refresh(b)
		enroll(b)
		call(b, "POST", "users/me/staff-invitations/"+rid+"/activate", map[string]any{}, 200)
		var em string
		if e = db.QueryRow(ctx, "SELECT email FROM staff_requests WHERE id=$1", rid).Scan(&em); e != nil {
			t.Fatal(e)
		}
		login(b, em)
		exec("UPDATE sessions SET mfa_authenticated=true WHERE user_id=(SELECT id FROM users WHERE email=$1)", em)
		return b
	}
	approve := map[string]string{"decision": "APPROVED", "reason": "Independent review confirms this operator appointment and purpose."}
	call(owner, "POST", "super-admin/account-requests/"+allocated[0]+"/decision", approve, 200)
	second := appoint(allocated[0], 77)
	call(owner, "POST", "super-admin/account-requests/"+allocated[1]+"/decision", approve, 200)
	var state string
	if e = db.QueryRow(ctx, "SELECT status FROM staff_requests WHERE id=$1", allocated[1]).Scan(&state); e != nil || state != "PENDING_SUPER_ADMIN_REVIEW" {
		t.Fatal("third appointment bypassed dual approval", state, e)
	}
	call(second, "POST", "super-admin/account-requests/"+allocated[1]+"/decision", approve, 200)
	third := appoint(allocated[1], 78)
	if got := call(owner, "GET", "super-admin/seats", nil, 200)["allocated"]; got != float64(3) {
		t.Fatal("seat conversion lost allocations", got)
	}
	thirdID := refresh(third)
	call(owner, "POST", "super-admin/admins/"+thirdID+"/status", map[string]any{"suspended": true, "reason": "Suspending the fixture operator and releasing its active seat."}, 200)
	if call(third, "GET", "auth/me", nil, 200)["user"] != nil {
		t.Fatal("suspended staff session remained active")
	}
	expireID := call(owner, "POST", "super-admin/seat-requests", map[string]any{"name": "Expiring operator", "email": "expiring-casework@example.test", "role": "super_admin", "reason": "A reservation used to validate expiration and safe seat release."}, 201)["id"].(string)
	exec("UPDATE staff_requests SET expires_at=now()-interval '1 second' WHERE id=$1", expireID)
	if got := call(owner, "GET", "super-admin/seats", nil, 200)["allocated"]; got != float64(2) {
		t.Fatal("expired reservation not released", got)
	}
	call(owner, "POST", "super-admin/admins/"+adminID+"/status", map[string]any{"suspended": true, "reason": "Revoking fixture caseworker access and invalidating sessions."}, 200)
	call(admin, "GET", "admin/complaints", nil, 401)
	var accesses int
	if e = db.QueryRow(ctx, "SELECT count(*) FROM audit_logs WHERE action='complaint.accessed' AND resource_id=$1", id).Scan(&accesses); e != nil || accesses == 0 {
		t.Fatal("sensitive access not audited", e)
	}
	if _, e = db.Exec(ctx, "DELETE FROM audit_logs"); e == nil {
		t.Fatal("audit logs were mutable")
	}
}

func TestComplaintTransitions(t *testing.T) {
	for _, tt := range []struct {
		from, to    string
		super, want bool
	}{
		{"SUBMITTED", "CLOSED", false, false}, {"ASSIGNED", "IN_PROGRESS", false, true}, {"IN_PROGRESS", "RESOLVED", false, true},
		{"AWAITING_USER", "IN_PROGRESS", false, true}, {"CLOSED", "UNDER_REVIEW", false, false}, {"CLOSED", "UNDER_REVIEW", true, true},
		{"ESCALATED", "UNDER_REVIEW", false, false}, {"ESCALATED", "UNDER_REVIEW", true, true}, {"RESOLVED", "CLOSED", false, true},
	} {
		if got := complaintTransition(tt.from, tt.to, tt.super); got != tt.want {
			t.Errorf("%s -> %s super=%v: %v", tt.from, tt.to, tt.super, got)
		}
	}
}
