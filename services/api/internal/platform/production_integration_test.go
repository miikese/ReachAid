package platform

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"reachaid/api/internal/auth"
	"reachaid/api/internal/importer"
	"reachaid/api/internal/mailer"
	"reachaid/api/migrations"
)

type testBrowser struct {
	cookie, csrf string
	ip           int
}

func TestProductionWorkflows(t *testing.T) {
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
	// Upgrade an existing Phase 1 database without re-running its foundation DDL.
	foundation, e := migrations.Files.ReadFile("001_foundation.sql")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec(ctx, string(foundation)); e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec(ctx, "INSERT INTO schema_migrations(version)VALUES('001_foundation.sql')"); e != nil {
		t.Fatal(e)
	}
	if migrations.Check(ctx, db) == nil {
		t.Fatal("incomplete schema accepted")
	}
	if e = migrations.Apply(ctx, db); e != nil {
		t.Fatal(e)
	}
	if e = migrations.Check(ctx, db); e != nil {
		t.Fatal("migration readiness", e)
	}
	if e = migrations.Apply(ctx, db); e != nil {
		t.Fatal("idempotent upgrade", e)
	}
	s := New(db, Config{Env: "test", Origin: "http://example.test", RateSecret: strings.Repeat("r", 40), FreshnessDays: 90})
	handler := s.Handler()
	call := func(b *testBrowser, method, path string, data any, expected int) map[string]any {
		t.Helper()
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
		if w.Code != expected {
			t.Fatalf("%s %s: want %d got %d %s", method, path, expected, w.Code, w.Body)
		}
		for _, cookie := range w.Result().Cookies() {
			if cookie.Name == "reachaid_session" {
				if cookie.MaxAge < 0 {
					b.cookie = ""
				} else {
					b.cookie = cookie.Name + "=" + cookie.Value
				}
			}
		}
		result := map[string]any{}
		if e = json.Unmarshal(w.Body.Bytes(), &result); e != nil {
			t.Fatal(e)
		}
		return result
	}
	refresh := func(b *testBrowser) {
		t.Helper()
		d := call(b, "GET", "auth/me", nil, 200)
		if d["user"] != nil {
			b.csrf = d["user"].(map[string]any)["csrf"].(string)
		}
	}
	password := "Isolated production workflow passphrase"
	owner, reviewer, outsider := &testBrowser{ip: 11}, &testBrowser{ip: 12}, &testBrowser{ip: 13}
	call(owner, "POST", "auth/register", map[string]any{"email": "claimant@example.test", "name": "Fixture claimant", "password": password, "consent": true}, 201)
	refresh(owner)
	var link string
	if e = db.QueryRow(ctx, "SELECT payload->>'url' FROM mail_outbox WHERE kind='email'").Scan(&link); e != nil {
		t.Fatal(e)
	}
	token := strings.Split(link, "?token=")[1]
	call(owner, "POST", "auth/email/verify", map[string]string{"token": token}, 200)
	call(owner, "POST", "auth/email/verify", map[string]string{"token": token}, 400)
	var ownerID string
	if e = db.QueryRow(ctx, "SELECT id::text FROM users WHERE email='claimant@example.test'").Scan(&ownerID); e != nil {
		t.Fatal(e)
	}
	for _, fixture := range []struct {
		email, role string
		b           *testBrowser
	}{{"reviewer@example.test", "verification_officer", reviewer}, {"outsider@example.test", "user", outsider}} {
		if _, e = db.Exec(ctx, "INSERT INTO users(email,name,password_hash,role,email_verified)VALUES($1,'Independent fixture',$2,$3,true)", fixture.email, auth.Hash(password), fixture.role); e != nil {
			t.Fatal(e)
		}
		call(fixture.b, "POST", "auth/login", map[string]string{"email": fixture.email, "password": password}, 200)
		refresh(fixture.b)
	}
	// Authorized imports remain unpublished, can be previewed, and are idempotent.
	facility := importer.Facility{Name: "TEST Authorized Facility", Identifier: "fixture-registry-1", Category: "Clinic", Ownership: "private", State: "Benue", LGA: "Otukpo", City: "Otukpo", Address: "TEST public facility address", Description: "Fictional isolated facility for workflow tests only.", SourceRecordID: "test-1"}
	preview, e := importer.Import(ctx, db, []importer.Facility{facility}, "Authorized test source", "TEST ONLY permission reference", "test operator", false)
	if e != nil || preview.New != 1 || preview.Applied {
		t.Fatal(preview, e)
	}
	preview, e = importer.Import(ctx, db, []importer.Facility{facility}, "Authorized test source", "TEST ONLY permission reference", "test operator", true)
	if e != nil || !preview.Applied {
		t.Fatal(preview, e)
	}
	again, e := importer.Import(ctx, db, []importer.Facility{facility}, "Authorized test source", "TEST ONLY permission reference", "test operator", true)
	if e != nil || again.Existing != 1 || again.Applied {
		t.Fatal("idempotency", again, e)
	}
	var org, service string
	if e = db.QueryRow(ctx, "SELECT o.id::text,s.id::text FROM organizations o JOIN services s ON s.organization_id=o.id WHERE o.source_record_id='test-1'").Scan(&org, &service); e != nil {
		t.Fatal(e)
	}
	call(outsider, "GET", "services/"+service, nil, 404)
	results := call(owner, "GET", "provider/organization-search?q=Authorized", nil, 200)
	if len(results["items"].([]any)) != 1 {
		t.Fatal("existing facility discovery")
	}
	claim := map[string]string{"organization_id": org, "evidence_url": "https://example.test/ownership", "private_note": "Private organizational evidence reference, no personal documents."}
	id := call(owner, "POST", "provider/claims", claim, 201)["id"].(string)
	call(owner, "POST", "provider/claims", claim, 409)
	if _, e = db.Exec(ctx, "UPDATE users SET role='verification_officer' WHERE id=$1", ownerID); e != nil {
		t.Fatal(e)
	}
	call(owner, "POST", "auth/login", map[string]string{"email": "claimant@example.test", "password": password}, 200)
	refresh(owner)
	decision := map[string]any{"decision": "approved", "reason": "Independent evidence and authorized representative confirmed.", "independently_checked": true}
	call(owner, "POST", "admin/claims/"+id+"/decision", decision, 409)
	call(reviewer, "POST", "admin/claims/"+id+"/decision", decision, 200)
	call(reviewer, "POST", "admin/claims/"+id+"/decision", decision, 409)
	call(outsider, "POST", "provider/claims", claim, 409)
	call(outsider, "GET", "services/"+service, nil, 404)
	if e = importer.Reverse(ctx, db, preview.BatchID, "test operator"); e == nil {
		t.Fatal("import reversal after onboarding accepted")
	}
	verification := call(owner, "POST", "provider/verification-requests", map[string]string{"service_id": service, "source_category": "Authorized fixture source", "evidence_url": "https://example.test/fixture", "private_note": "Private evidence must never appear in public service output."}, 201)["id"].(string)
	call(owner, "POST", "admin/verification-requests/"+verification+"/decision", decision, 409)
	decision["confirmed_fields"] = []string{"services", "hours"}
	call(reviewer, "POST", "admin/verification-requests/"+verification+"/decision", decision, 200)
	published := call(outsider, "GET", "services/"+service, nil, 200)
	if published["trust_status"] != "verified" {
		t.Fatal("publication")
	}
	fields := published["field_confirmations"].(map[string]any)
	if fields["contact"] != nil || fields["identity"] != nil || fields["services"] == nil {
		t.Fatal("verification scope inflated", fields)
	}
	raw, _ := json.Marshal(published)
	if strings.Contains(string(raw), "Private evidence") {
		t.Fatal("evidence leaked")
	}
	proposal := map[string]any{"name": "TEST Updated Facility", "description": "Independently reviewed fixture description with accurate service information.", "version": published["version"], "phone": "+2348012345678", "hours": map[string]string{"monday": "08:00-17:00"}}
	call(outsider, "PATCH", "provider/services/"+service, proposal, 403)
	change := call(owner, "PATCH", "provider/services/"+service, proposal, 202)["id"].(string)
	call(owner, "PATCH", "provider/services/"+service, proposal, 409)
	if call(outsider, "GET", "services/"+service, nil, 200)["name"] == proposal["name"] {
		t.Fatal("unreviewed proposal leaked")
	}
	call(owner, "POST", "admin/change-requests/"+change+"/decision", decision, 409)
	call(reviewer, "POST", "admin/change-requests/"+change+"/decision", decision, 200)
	if call(outsider, "GET", "services/"+service, nil, 200)["name"] != proposal["name"] {
		t.Fatal("approved change not applied")
	}
	call(owner, "PATCH", "provider/services/"+service, proposal, 409)
	// A concurrent listing revision cannot be overwritten by an older proposal.
	current := call(outsider, "GET", "services/"+service, nil, 200)
	proposal["version"] = current["version"]
	stale := call(owner, "PATCH", "provider/services/"+service, proposal, 202)["id"].(string)
	if _, e = db.Exec(ctx, "UPDATE services SET version=version+1 WHERE id=$1", service); e != nil {
		t.Fatal(e)
	}
	call(reviewer, "POST", "admin/change-requests/"+stale+"/decision", decision, 409)
	// Team roles cannot escalate to owner; transfers need consent and a separate reviewer.
	call(owner, "POST", "provider/team/invite", map[string]string{"organization_id": org, "email": "outsider@example.test", "role": "owner"}, 400)
	revokedInvite := call(owner, "POST", "provider/team/invite", map[string]string{"organization_id": org, "email": "outsider@example.test", "role": "viewer"}, 201)["id"].(string)
	var revokedURL string
	if e = db.QueryRow(ctx, "SELECT payload->>'url' FROM mail_outbox WHERE dedup_key=$1", "team-invite/"+revokedInvite).Scan(&revokedURL); e != nil {
		t.Fatal(e)
	}
	call(outsider, "POST", "provider/invitations/"+revokedInvite+"/revoke", map[string]string{"organization_id": org}, 403)
	call(owner, "POST", "provider/invitations/"+revokedInvite+"/revoke", map[string]string{"organization_id": org}, 200)
	call(outsider, "POST", "provider/invitations/accept", map[string]string{"token": strings.Split(revokedURL, "?invitation=")[1]}, 400)
	call(owner, "POST", "provider/team/invite", map[string]string{"organization_id": org, "email": "outsider@example.test", "role": "viewer"}, 201)
	var invitationURL string
	if e = db.QueryRow(ctx, "SELECT payload->>'url' FROM mail_outbox WHERE kind='team invitation' ORDER BY created_at DESC LIMIT 1").Scan(&invitationURL); e != nil {
		t.Fatal(e)
	}
	invitation := strings.Split(invitationURL, "?invitation=")[1]
	call(owner, "POST", "provider/invitations/accept", map[string]string{"token": invitation}, 400)
	call(outsider, "POST", "provider/invitations/accept", map[string]string{"token": invitation}, 200)
	call(outsider, "POST", "provider/invitations/accept", map[string]string{"token": invitation}, 400)
	proposal["version"] = call(outsider, "GET", "services/"+service, nil, 200)["version"]
	call(outsider, "PATCH", "provider/services/"+service, proposal, 403)
	var staffID string
	if e = db.QueryRow(ctx, "SELECT id::text FROM users WHERE email='outsider@example.test'").Scan(&staffID); e != nil {
		t.Fatal(e)
	}
	call(owner, "POST", "provider/team/role", map[string]string{"organization_id": org, "user_id": staffID, "role": "owner"}, 400)
	call(owner, "POST", "provider/team/role", map[string]string{"organization_id": org, "user_id": staffID, "role": "editor"}, 200)
	cancelledTransfer := call(owner, "POST", "provider/transfers", map[string]string{"organization_id": org, "recipient_id": staffID, "reason": "TEST proposed transfer subsequently cancelled by its owner."}, 201)["id"].(string)
	call(owner, "POST", "provider/transfers/"+cancelledTransfer+"/cancel", map[string]string{}, 200)
	call(outsider, "POST", "provider/transfers/"+cancelledTransfer+"/consent", map[string]string{}, 409)
	transfer := call(owner, "POST", "provider/transfers", map[string]string{"organization_id": org, "recipient_id": staffID, "reason": "TEST transfer to authorized existing staff member."}, 201)["id"].(string)
	call(reviewer, "POST", "admin/transfers/"+transfer+"/decision", decision, 409)
	call(outsider, "POST", "provider/transfers/"+transfer+"/consent", map[string]string{}, 200)
	call(owner, "POST", "admin/transfers/"+transfer+"/decision", decision, 409)
	call(reviewer, "POST", "admin/transfers/"+transfer+"/decision", decision, 200)
	call(owner, "POST", "provider/team/invite", map[string]string{"organization_id": org, "email": "reviewer@example.test", "role": "viewer"}, 403)
	// Appeals use a different reviewer and reopen an assigned review without publishing.
	againReview := call(owner, "POST", "provider/verification-requests", map[string]string{"service_id": service, "source_category": "Fixture reconfirmation", "evidence_url": "https://example.test/reconfirmation", "private_note": "Fictional reconfirmation evidence for independent review."}, 201)["id"].(string)
	reviewerID := call(reviewer, "GET", "auth/me", nil, 200)["user"].(map[string]any)["id"].(string)
	call(reviewer, "POST", "admin/verification-requests/"+againReview+"/assignment", map[string]string{"reviewer_id": reviewerID}, 200)
	reject := map[string]any{"decision": "rejected", "reason": "Fictional reconfirmation requires additional independently checked evidence.", "independently_checked": false}
	call(reviewer, "POST", "admin/verification-requests/"+againReview+"/decision", reject, 200)
	call(outsider, "GET", "services/"+service, nil, 404)
	appeal := call(owner, "POST", "provider/appeals", map[string]string{"request_id": againReview, "reason": "Additional public organizational evidence supports reconsideration.", "evidence_url": "https://example.test/appeal"}, 201)["id"].(string)
	call(reviewer, "POST", "admin/appeals/"+appeal+"/decision", decision, 409)
	appealReviewer := &testBrowser{ip: 16}
	if _, e = db.Exec(ctx, "INSERT INTO users(email,name,password_hash,role,email_verified)VALUES('appeal-reviewer@example.test','Separate appeal reviewer',$1,'verification_officer',true)", auth.Hash(password)); e != nil {
		t.Fatal(e)
	}
	call(appealReviewer, "POST", "auth/login", map[string]string{"email": "appeal-reviewer@example.test", "password": password}, 200)
	refresh(appealReviewer)
	call(appealReviewer, "POST", "admin/appeals/"+appeal+"/decision", decision, 200)
	call(outsider, "GET", "services/"+service, nil, 404)
	call(reviewer, "POST", "admin/verification-requests/"+againReview+"/decision", decision, 409)
	call(appealReviewer, "POST", "admin/verification-requests/"+againReview+"/decision", decision, 200)
	if _, e = db.Exec(ctx, "UPDATE users SET role='admin' WHERE email='reviewer@example.test'"); e != nil {
		t.Fatal(e)
	}
	call(reviewer, "POST", "auth/login", map[string]string{"email": "reviewer@example.test", "password": password}, 200)
	refresh(reviewer)
	call(reviewer, "POST", "admin/listings/"+service+"/safety", map[string]string{"status": "suspended", "reason": "Fixture safety investigation requires restricted publication."}, 200)
	call(outsider, "GET", "services/"+service, nil, 404)
	restoration := call(owner, "POST", "provider/verification-requests", map[string]string{"service_id": service, "source_category": "Fixture restoration evidence", "evidence_url": "https://example.test/restored", "private_note": "Fictional independent restoration evidence after safety review."}, 201)["id"].(string)
	call(reviewer, "POST", "admin/verification-requests/"+restoration+"/decision", decision, 200)
	call(outsider, "GET", "services/"+service, nil, 200)
	// Real queued delivery is bounded and one-time; no private payload survives acceptance.
	s.Config.MailProvider = "resend"
	call(owner, "POST", "auth/password/forgot", map[string]string{"email": "claimant@example.test"}, 200)
	sender := &recordingSender{}
	if e = s.DeliverMail(ctx, sender); e != nil || len(sender.messages) != 1 {
		t.Fatal("outbox", e, len(sender.messages))
	}
	if e = s.DeliverMail(ctx, sender); e != nil || len(sender.messages) != 1 {
		t.Fatal("outbox delivered twice", e)
	}
	resetToken := strings.Split(strings.Split(sender.messages[0].Text, "?token=")[1], "\n")[0]
	oldOwner := *owner
	call(owner, "POST", "auth/password/reset", map[string]string{"token": resetToken, "password": password}, 200)
	call(owner, "POST", "auth/password/reset", map[string]string{"token": resetToken, "password": password}, 400)
	call(&oldOwner, "GET", "users/me", nil, 401)
	call(owner, "POST", "auth/login", map[string]string{"email": "claimant@example.test", "password": password}, 200)
	refresh(owner)
	// MFA elevation rotates the session and rejects both OTP and recovery-code replays.
	setup := call(reviewer, "POST", "auth/mfa/setup", map[string]string{"password": password}, 200)
	oldReviewer := *reviewer
	otp := auth.TOTP(setup["secret"].(string), time.Now().Unix()/30)
	enabled := call(reviewer, "POST", "auth/mfa/enable", map[string]string{"code": otp}, 200)
	refresh(reviewer)
	call(&oldReviewer, "GET", "users/me", nil, 401)
	call(reviewer, "POST", "auth/mfa/verify", map[string]string{"code": otp}, 401)
	recovery := enabled["recovery_codes"].([]any)[0].(string)
	call(reviewer, "POST", "auth/mfa/verify", map[string]string{"code": recovery}, 200)
	refresh(reviewer)
	call(reviewer, "POST", "auth/mfa/verify", map[string]string{"code": recovery}, 401)
	call(reviewer, "GET", "admin/verification-requests", nil, 200)
	liveReview := call(owner, "POST", "provider/verification-requests", map[string]string{"service_id": service, "source_category": "Fixture live publication gate", "evidence_url": "https://example.test/live-gate", "private_note": "Fictional evidence to verify live publication scope requirements."}, 201)["id"].(string)
	s.Config.Env = "production"
	s.Config.ReleaseState = "public"
	call(reviewer, "POST", "admin/verification-requests/"+liveReview+"/decision", decision, 400)
	liveDecision := map[string]any{"decision": "approved", "reason": "Fixture identity, public contact and offered services independently confirmed.", "independently_checked": true, "confirmed_fields": []string{"identity", "contact", "services"}, "contact_checked_at": time.Now().UTC().Format(time.RFC3339)}
	call(reviewer, "POST", "admin/verification-requests/"+liveReview+"/decision", liveDecision, 200)
	s.Config.Env = "test"
	s.Config.ReleaseState = ""
	if _, e = db.Exec(ctx, "UPDATE sessions SET reauthenticated_at=now()-interval '16 minutes' WHERE user_id=(SELECT id FROM users WHERE email='reviewer@example.test')"); e != nil {
		t.Fatal(e)
	}
	call(reviewer, "GET", "admin/verification-requests", nil, 403)
	call(reviewer, "POST", "auth/mfa/verify", map[string]string{"code": enabled["recovery_codes"].([]any)[1].(string)}, 200)
	refresh(reviewer)
	call(reviewer, "GET", "admin/verification-requests", nil, 403)
	call(reviewer, "POST", "auth/reauthenticate", map[string]string{"password": password, "code": enabled["recovery_codes"].([]any)[2].(string)}, 200)
	refresh(reviewer)
	call(reviewer, "GET", "admin/verification-requests", nil, 200)

	call(reviewer, "POST", "auth/logout-all", map[string]string{"password": password}, 200)
	call(reviewer, "GET", "users/me", nil, 401)
	// Failed deliveries stop after five attempts; an abandoned final lease becomes failed.
	failing := &recordingSender{fail: true}
	for i := 0; i < 5; i++ {
		if _, e = db.Exec(ctx, "UPDATE mail_outbox SET next_attempt_at=now() WHERE status='pending'"); e != nil {
			t.Fatal(e)
		}
		if e = s.DeliverMail(ctx, failing); e != nil {
			t.Fatal(e)
		}
	}
	var exhausted bool
	if e = db.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM mail_outbox WHERE status='failed' AND attempts=5) AND NOT EXISTS(SELECT 1 FROM mail_outbox WHERE attempts>5)").Scan(&exhausted); e != nil || !exhausted {
		t.Fatal("unbounded or missing retry exhaustion", e)
	}
	// Pilot access is explicit and cannot be obtained by merely registering or owning a listing.
	s.Config.Env = "production"
	s.Config.ReleaseState = "pilot"
	call(&testBrowser{ip: 17}, "GET", "services", nil, 401)
	call(outsider, "GET", "services", nil, 403)
	if _, e = db.Exec(ctx, "UPDATE users SET pilot_access=true WHERE email='outsider@example.test'"); e != nil {
		t.Fatal(e)
	}
	call(outsider, "GET", "services", nil, 200)
	s.Config.ReleaseState = "public"
	call(&testBrowser{ip: 17}, "GET", "services", nil, 200)
	s.Config.RegistrationOpen = true
	if _, e = db.Exec(ctx, "UPDATE mail_outbox SET status='failed' WHERE kind='reset'"); e != nil {
		t.Fatal(e)
	}
	call(&testBrowser{ip: 18}, "POST", "auth/register", map[string]any{"email": "mail-outage@example.test", "name": "Mail outage fixture", "password": password, "consent": true}, 503)
	// Registration must not create an account or session in an unconfigured live environment.
	s.Config.Env = "production"
	s.Config.RegistrationOpen = false
	call(&testBrowser{ip: 14}, "POST", "auth/register", map[string]any{"email": "blocked@example.test", "name": "Blocked fixture", "password": password, "consent": true}, 503)
	var blocked bool
	if e = db.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM users WHERE email='blocked@example.test')").Scan(&blocked); e != nil || blocked {
		t.Fatal("closed registration wrote an account", e)
	}
	// Suspended and disputed information cannot be found through public details.
	s.Config.Env = "test"
	if _, e = db.Exec(ctx, "UPDATE services SET trust_status='disputed' WHERE id=$1", service); e != nil {
		t.Fatal(e)
	}
	call(outsider, "GET", "services/"+service, nil, 404)
	if _, e = db.Exec(ctx, "INSERT INTO deployment_environment(name)VALUES('production')"); e != nil {
		t.Fatal(e)
	}
	if ValidateDatabase(ctx, db, Config{Env: "development"}) == nil {
		t.Fatal("development startup accepted production database")
	}
	var originalChecksum string
	if e = db.QueryRow(ctx, "SELECT checksum FROM schema_migrations WHERE version='001_foundation.sql'").Scan(&originalChecksum); e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec(ctx, "UPDATE schema_migrations SET checksum='tampered' WHERE version='001_foundation.sql'"); e != nil {
		t.Fatal(e)
	}
	if migrations.Check(ctx, db) == nil || migrations.Apply(ctx, db) == nil {
		t.Fatal("altered applied migration accepted")
	}
	// Leave the isolated shared CI fixture database usable for subsequent image/browser setup.
	if _, e = db.Exec(ctx, "UPDATE schema_migrations SET checksum=$1 WHERE version='001_foundation.sql'", originalChecksum); e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec(ctx, "DELETE FROM deployment_environment"); e != nil {
		t.Fatal(e)
	}

}

type recordingSender struct {
	messages []mailer.Message
	fail     bool
}

func (s *recordingSender) Send(_ context.Context, m mailer.Message) (string, error) {
	s.messages = append(s.messages, m)
	if s.fail {
		return "", fmt.Errorf("fixture failure")
	}
	return "fixture-message", nil
}
