package platform

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"reachaid/api/internal/auth"
)

type staffProposal struct {
	Name   string            `json:"name"`
	Email  string            `json:"email"`
	Role   string            `json:"role"`
	Reason string            `json:"reason"`
	Scope  map[string]string `json:"scope"`
}

const staffFields = `jsonb_build_object('id',r.id,'name',r.name,'email',r.email,'role',r.role,'scope',r.scope,'reason',r.reason,'status',r.status,'requested_by',r.requested_by,'expires_at',r.expires_at,'created_at',r.created_at,'decisions',coalesce((SELECT jsonb_agg(jsonb_build_object('reviewer',d.reviewer,'decision',d.decision,'reason',d.reason,'created_at',d.created_at) ORDER BY d.created_at) FROM staff_request_decisions d WHERE d.request_id=r.id),'[]'::jsonb))`

func (s *Server) staff(w http.ResponseWriter, r *http.Request, path string) (bool, error) {
	if path == "auth/staff-invitations/claim" {
		return true, s.claimStaff(w, r)
	}
	if path == "users/me/notifications" || strings.HasPrefix(path, "users/me/notifications/") {
		return true, s.notificationInbox(w, r, path)
	}
	if path == "users/me/staff-invitations" || strings.HasPrefix(path, "users/me/staff-invitations/") {
		return true, s.activateStaff(w, r, path)
	}
	if !strings.HasPrefix(path, "super-admin/") && !strings.HasPrefix(path, "admin/account-requests") {
		return false, nil
	}
	super := strings.HasPrefix(path, "super-admin/")
	roles := []string{"admin", "super_admin"}
	if super {
		roles = []string{"super_admin"}
	}
	u, e := s.authorize(r, roles...)
	if e != nil {
		return true, e
	}
	if e = s.privileged(r, u); e != nil {
		return true, e
	}
	ctx := r.Context()
	if r.Method != "GET" && !u.MFA {
		return true, bad(403, "Confirm your authenticator in account security before changing staff access.")
	}
	if (path == "admin/account-requests" || path == "super-admin/admin-invitations" || path == "super-admin/seat-requests") && r.Method == "POST" {
		return true, s.proposeStaff(w, r, u, path)
	}
	if strings.HasPrefix(path, "admin/account-requests/") && strings.HasSuffix(path, "/clarification") && r.Method == "POST" {
		id := strings.TrimSuffix(strings.TrimPrefix(path, "admin/account-requests/"), "/clarification")
		if !UUID(id) {
			return true, bad(404, "Request not found.")
		}
		var d struct{ Reason string }
		if e = readJSON(w, r, &d); e != nil {
			return true, e
		}
		if !textLength(d.Reason, 15, 2000) {
			return true, bad(400, "Provide the requested clarification in 15–2,000 characters.")
		}
		tx, e := s.staffTransaction(r, u, false)
		if e != nil {
			return true, e
		}
		defer tx.Rollback(ctx)
		result, e := tx.Exec(ctx, "UPDATE staff_requests SET reason=$3,status='PENDING_SUPER_ADMIN_REVIEW',review_round=review_round+1,updated_at=now() WHERE id=$1 AND requested_by=$2 AND status='NEEDS_INFORMATION' AND expires_at>now()", id, u.ID, d.Reason)
		if e != nil {
			return true, e
		}
		if result.RowsAffected() != 1 {
			return true, bad(409, "This request is not awaiting clarification from you.")
		}
		if e = audit(ctx, tx, u, "staff.clarified", id, "NEEDS_INFORMATION", "PENDING_SUPER_ADMIN_REVIEW", d.Reason); e != nil {
			return true, e
		}
		if e = tx.Commit(ctx); e != nil {
			return true, e
		}
		s.message(w, "Clarification submitted. A fresh review is required.")
		return true, nil
	}
	if (path == "super-admin/account-requests" || path == "admin/account-requests/mine" || path == "admin/account-requests") && r.Method == "GET" {
		limit, offset, e := pageBounds(r)
		if e != nil {
			return true, e
		}
		rows, e := s.DB.Query(ctx, "SELECT "+staffFields+" FROM staff_requests r WHERE ($1 OR r.requested_by=$2) ORDER BY r.created_at DESC,r.id LIMIT $3 OFFSET $4", super, u.ID, limit, offset)
		if e != nil {
			return true, e
		}
		return true, rawRows(w, rows, "items")
	}
	if strings.HasPrefix(path, "super-admin/account-requests/") && strings.HasSuffix(path, "/decision") && r.Method == "POST" {
		id := strings.TrimSuffix(strings.TrimPrefix(path, "super-admin/account-requests/"), "/decision")
		return true, s.decideStaff(w, r, u, id)
	}
	if path == "super-admin/seats" && r.Method == "GET" {
		tx, e := s.staffTransaction(r, u, true)
		if e != nil {
			return true, e
		}
		defer tx.Rollback(ctx)
		if e = s.expireStaff(ctx, tx); e != nil {
			return true, e
		}
		rows, e := tx.Query(ctx, `SELECT jsonb_build_object('seat',s.seat,'user_id',s.user_id,'request_id',s.request_id,'name',coalesce(u.name,r.name),'email',coalesce(u.email,r.email),'allocation',CASE WHEN s.user_id IS NULL THEN 'reserved' ELSE 'active' END) FROM super_admin_seats s LEFT JOIN users u ON u.id=s.user_id LEFT JOIN staff_requests r ON r.id=s.request_id ORDER BY s.seat`)
		if e != nil {
			return true, e
		}
		items := []json.RawMessage{}
		for rows.Next() {
			var raw json.RawMessage
			if e = rows.Scan(&raw); e != nil {
				rows.Close()
				return true, e
			}
			items = append(items, raw)
		}
		e = rows.Err()
		rows.Close()
		if e != nil {
			return true, e
		}
		if e = tx.Commit(ctx); e != nil {
			return true, e
		}
		respond(w, 200, map[string]any{"capacity": 3, "allocated": len(items), "items": items})
		return true, nil
	}
	if path == "super-admin/admins" && r.Method == "GET" {
		limit, offset, e := pageBounds(r)
		if e != nil {
			return true, e
		}
		rows, e := s.DB.Query(ctx, `SELECT jsonb_build_object('id',u.id,'name',u.name,'email',u.email,'role',u.role,'suspended',u.suspended,'scope',coalesce(sc.scope,'{}'),'mfa_enabled',EXISTS(SELECT 1 FROM user_mfa m WHERE m.user_id=u.id AND m.enabled)) FROM users u LEFT JOIN staff_scopes sc ON sc.user_id=u.id WHERE u.role<>'user' ORDER BY u.created_at,u.id LIMIT $1 OFFSET $2`, limit, offset)
		if e != nil {
			return true, e
		}
		return true, rawRows(w, rows, "items")
	}
	if strings.HasPrefix(path, "super-admin/admins/") && strings.HasSuffix(path, "/status") && r.Method == "POST" {
		return true, s.staffStatus(w, r, u, strings.TrimSuffix(strings.TrimPrefix(path, "super-admin/admins/"), "/status"))
	}
	if path == "super-admin/overview" && r.Method == "GET" {
		var raw json.RawMessage
		e = s.DB.QueryRow(ctx, `SELECT jsonb_build_object(
   'registered_users',(SELECT count(*) FROM users),'active_administrators',(SELECT count(*) FROM users WHERE role='admin' AND NOT suspended),
   'super_admin_seats',(SELECT count(*) FROM super_admin_seats),'pending_staff_requests',(SELECT count(*) FROM staff_requests WHERE status IN('PENDING_SUPER_ADMIN_REVIEW','NEEDS_INFORMATION') AND expires_at>now()),
   'pending_verifications',(SELECT count(*) FROM verification_requests WHERE status='submitted'),
   'total_complaints',(SELECT count(*) FROM complaints),'new_complaints',(SELECT count(*) FROM complaints WHERE status IN('SUBMITTED','PENDING_REVIEW')),
   'assigned_complaints',(SELECT count(*) FROM complaints WHERE assigned_to IS NOT NULL AND status NOT IN('RESOLVED','CLOSED','REJECTED')),
   'overdue_complaints',(SELECT count(*) FROM complaints WHERE due_at<now() AND status NOT IN('RESOLVED','CLOSED','REJECTED')),
   'escalated_complaints',(SELECT count(*) FROM complaints WHERE status='ESCALATED'),
   'resolved_complaints',(SELECT count(*) FROM complaints WHERE status='RESOLVED'),'closed_complaints',(SELECT count(*) FROM complaints WHERE status='CLOSED'),
   'verified_listings',(SELECT count(*) FROM services WHERE trust_status='verified' AND review_due_at>now() AND is_demo=$1),
   'listings_due',(SELECT count(*) FROM services WHERE review_due_at<now() AND is_demo=$1),
   'security_alerts',(SELECT count(*) FROM mail_outbox WHERE status='failed'))`, s.Config.Demo).Scan(&raw)
		if e != nil {
			return true, e
		}
		respond(w, 200, raw)
		return true, nil
	}
	if path == "super-admin/requests" && r.Method == "GET" {
		limit, offset, e := pageBounds(r)
		if e != nil {
			return true, e
		}
		rows, e := s.DB.Query(ctx, `SELECT jsonb_build_object('id',id,'type',kind,'status',status,'created_at',created_at,'risk',risk,'href',href) FROM (
   SELECT id,'staff account' kind,status,created_at,CASE WHEN role='super_admin' THEN 'high' ELSE 'standard' END risk,'/super-admin/admins/' href FROM staff_requests
   UNION ALL SELECT id,'provider verification',status,created_at,'sensitive','/admin/verifications/' FROM verification_requests
   UNION ALL SELECT id,'ownership claim',status,created_at,'high','/admin/claims/' FROM organization_claims
   UNION ALL SELECT id,'service change',status,created_at,'standard','/admin/changes/' FROM service_change_requests
   UNION ALL SELECT id,'ownership transfer',status,created_at,'high','/admin/transfers/' FROM ownership_transfers
   UNION ALL SELECT id,'verification appeal',status,created_at,'sensitive','/admin/appeals/' FROM verification_appeals
   UNION ALL SELECT id,'community report',status,created_at,'standard','/admin/moderation/' FROM listing_reports
   UNION ALL SELECT id,'complaint escalation',status,created_at,'sensitive','/super-admin/complaints/' FROM complaints WHERE status='ESCALATED'
  ) requests ORDER BY created_at DESC,id LIMIT $1 OFFSET $2`, limit, offset)
		if e != nil {
			return true, e
		}
		return true, rawRows(w, rows, "items")
	}
	if path == "super-admin/audit-logs" && r.Method == "GET" {
		limit, offset, e := pageBounds(r)
		if e != nil {
			return true, e
		}
		rows, e := s.DB.Query(ctx, "SELECT to_jsonb(a) FROM audit_logs a ORDER BY created_at DESC,id LIMIT $1 OFFSET $2", limit, offset)
		if e != nil {
			return true, e
		}
		return true, rawRows(w, rows, "items")
	}
	return true, bad(404, "This staff operation is unavailable.")
}

func (s *Server) proposeStaff(w http.ResponseWriter, r *http.Request, u User, path string) error {
	var d staffProposal
	if e := readJSON(w, r, &d); e != nil {
		return e
	}
	em, valid := email(d.Email)
	d.Name = strings.TrimSpace(d.Name)
	d.Reason = strings.TrimSpace(d.Reason)
	if !valid || em == u.Email || !textLength(d.Name, 2, 80) || !textLength(d.Reason, 15, 2000) || !privilegedRole(d.Role) {
		return bad(400, "Provide a different person's name/email, an allowed staff role and a reason of 15–2,000 characters.")
	}
	if d.Role == "super_admin" && (u.Role != "super_admin" || path != "super-admin/seat-requests") {
		return bad(403, "Super-administrator appointments require the seat approval workflow.")
	}
	if path == "super-admin/seat-requests" && d.Role != "super_admin" {
		return bad(400, "Seat requests must name the super-administrator role.")
	}
	if len(d.Scope) > 3 {
		return bad(400, "Choose a geographic and category scope.")
	}
	for k, v := range d.Scope {
		if (k != "location" && k != "category" && k != "purpose") || !textLength(v, 1, 200) {
			return bad(400, "Scope supports location, category and purpose only.")
		}
	}
	if e := s.limit(r, "staff-proposal-"+u.ID, 10, time.Hour); e != nil {
		return e
	}
	ctx := r.Context()
	tx, e := s.staffTransaction(r, u, u.Role == "super_admin")
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	if e = s.expireStaff(ctx, tx); e != nil {
		return e
	}
	var exists bool
	if e = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM staff_requests WHERE email=$1 AND status IN('PENDING_SUPER_ADMIN_REVIEW','NEEDS_INFORMATION','INVITED','ACCEPTED'))", em).Scan(&exists); e != nil {
		return e
	}
	if exists {
		return bad(409, "An open request already exists for this email.")
	}
	var target, base string
	e = tx.QueryRow(ctx, "SELECT id::text,role FROM users WHERE email=$1 AND NOT suspended", em).Scan(&target, &base)
	if e != nil && e != pgx.ErrNoRows {
		return e
	}
	if base == d.Role || base == "super_admin" {
		return bad(409, "This account already holds the role or requires a separate super-administrator recovery review.")
	}
	scope, _ := json.Marshal(d.Scope)
	if d.Scope == nil {
		scope = []byte("{}")
	}
	var id string
	if e = tx.QueryRow(ctx, "INSERT INTO staff_requests(requested_by,name,email,role,scope,reason,target_user,base_role)VALUES($1,$2,$3,$4,$5,$6,nullif($7,'')::uuid,nullif($8,'')) RETURNING id::text", u.ID, d.Name, em, d.Role, scope, d.Reason, target, base).Scan(&id); e != nil {
		return e
	}
	if d.Role == "super_admin" {
		result, e := tx.Exec(ctx, "INSERT INTO super_admin_seats(seat,request_id)SELECT n,$1 FROM generate_series(1,3) n WHERE NOT EXISTS(SELECT 1 FROM super_admin_seats WHERE seat=n) ORDER BY n LIMIT 1", id)
		if e != nil {
			return e
		}
		if result.RowsAffected() != 1 {
			return bad(409, "All three super-administrator seats are already active or reserved.")
		}
	}
	if path == "super-admin/admin-invitations" {
		if _, e = tx.Exec(ctx, "INSERT INTO staff_request_decisions(request_id,reviewer,decision,reason)VALUES($1,$2,'APPROVED',$3)", id, u.ID, d.Reason); e != nil {
			return e
		}
		if e = s.inviteStaff(r, tx, id, em, d.Name); e != nil {
			return e
		}
	}
	if e = audit(ctx, tx, u, "staff.requested", id, "", d.Role, d.Reason); e != nil {
		return e
	}
	if e = s.notifySuperAdmins(ctx, tx, u.ID, "staff review requested", "/super-admin/admins/"); e != nil {
		return e
	}
	if e = tx.Commit(ctx); e != nil {
		return e
	}
	respond(w, 201, map[string]string{"id": id, "message": "Staff request recorded. Privileges remain inactive until approval, email acceptance, MFA and staff policy acceptance."})
	return nil
}

func (s *Server) inviteStaff(r *http.Request, tx pgx.Tx, id, em, name string) error {
	if s.Config.Live() && s.Config.MailProvider != "resend" {
		return bad(503, "Configure verified staff invitation email delivery before issuing an invitation.")
	}
	token := auth.Token()
	ctx := r.Context()
	if _, e := tx.Exec(ctx, "UPDATE staff_requests SET status='INVITED',token_hash=$2,updated_at=now() WHERE id=$1", id, digest(token)); e != nil {
		return e
	}
	// The outbox uses a private recipient override for invitees without accounts.
	status := "captured"
	if s.Config.MailProvider == "resend" {
		status = "pending"
	}
	link := s.Config.Origin + "/staff-invitation/#token=" + token
	raw, _ := json.Marshal(mailPayload{Subject: "Your ReachAid staff invitation", URL: link, Text: "You have been invited to ReachAid. Accept this invitation, establish your own account and enroll an authenticator before staff access activates: " + link + "\n\nThis single-use invitation expires in seven days. It contains no password."})
	_, e := tx.Exec(ctx, "INSERT INTO mail_outbox(user_id,kind,payload,status,dedup_key,expires_at,recipient_email)VALUES(NULL,'staff invitation',$1,$2,$3,(SELECT expires_at FROM staff_requests WHERE id=$4),$5)", raw, status, "staff-invite/"+id, id, em)
	return e
}

func (s *Server) decideStaff(w http.ResponseWriter, r *http.Request, u User, id string) error {
	if !UUID(id) {
		return bad(404, "Staff request not found.")
	}
	var d struct{ Decision, Reason string }
	if e := readJSON(w, r, &d); e != nil {
		return e
	}
	if !textLength(d.Reason, 15, 2000) || (d.Decision != "APPROVED" && d.Decision != "REJECTED" && d.Decision != "NEEDS_INFORMATION" && d.Decision != "REVOKED") {
		return bad(400, "Choose a decision and provide a reason of 15–2,000 characters.")
	}
	ctx := r.Context()
	tx, e := s.staffTransaction(r, u, true)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	if e = s.expireStaff(ctx, tx); e != nil {
		return e
	}
	var requester, em, role, status, name string
	if e = tx.QueryRow(ctx, "SELECT coalesce(requested_by::text,''),email,role,status,name FROM staff_requests WHERE id=$1 FOR UPDATE", id).Scan(&requester, &em, &role, &status, &name); e != nil {
		return bad(404, "Staff request not found.")
	}
	if em == u.Email || (requester == u.ID && role != "super_admin") {
		return bad(409, "You cannot approve your own account or a staff request you submitted. Use direct invitations for authorized provisioning.")
	}
	if status == "ACTIVE" || status == "REJECTED" || status == "REVOKED" || status == "EXPIRED" {
		return bad(409, "This request is final. Submit a new request for a material change.")
	}
	issued := status == "INVITED" || status == "ACCEPTED"
	if issued && d.Decision != "REVOKED" && !(role == "super_admin" && d.Decision == "APPROVED") {
		return bad(409, "An issued invitation can only be revoked.")
	}
	if _, e = tx.Exec(ctx, "INSERT INTO staff_request_decisions(request_id,reviewer,decision,reason,review_round)SELECT id,$2,$3,$4,review_round FROM staff_requests WHERE id=$1 ON CONFLICT DO NOTHING", id, u.ID, d.Decision, d.Reason); e != nil {
		return e
	}
	next := d.Decision
	if d.Decision == "APPROVED" {
		var eligible, votes int
		if e = tx.QueryRow(ctx, "SELECT count(*) FROM users WHERE role='super_admin' AND NOT suspended AND email_verified").Scan(&eligible); e != nil {
			return e
		}
		if e = tx.QueryRow(ctx, "SELECT count(*) FROM staff_request_decisions d JOIN users u ON u.id=d.reviewer JOIN staff_requests r ON r.id=d.request_id WHERE d.request_id=$1 AND d.review_round=r.review_round AND d.decision='APPROVED' AND u.role='super_admin' AND NOT u.suspended AND u.email_verified", id).Scan(&votes); e != nil {
			return e
		}
		required := 1
		if role == "super_admin" && eligible >= 2 {
			required = 2
		}
		if issued {
			next = status
		} else if votes >= required {
			if e = s.inviteStaff(r, tx, id, em, name); e != nil {
				return e
			}
			next = "INVITED"
		} else {
			next = status
		}
	} else {
		if _, e = tx.Exec(ctx, "UPDATE staff_requests SET status=$2,token_hash=NULL,updated_at=now() WHERE id=$1", id, next); e != nil {
			return e
		}
		if next == "REJECTED" || next == "REVOKED" {
			if _, e = tx.Exec(ctx, "DELETE FROM super_admin_seats WHERE request_id=$1", id); e != nil {
				return e
			}
			if _, e = tx.Exec(ctx, "UPDATE mail_outbox SET status='expired',payload='{}' WHERE dedup_key=$1 AND status IN('captured','pending','sending')", "staff-invite/"+id); e != nil {
				return e
			}
		}
	}
	reason := d.Reason
	if role == "super_admin" {
		var n int
		if e = tx.QueryRow(ctx, "SELECT count(*) FROM users WHERE role='super_admin' AND NOT suspended").Scan(&n); e != nil {
			return e
		}
		if n == 1 {
			reason = "Sole-owner bootstrap appointment: " + reason
		}
	}
	if e = audit(ctx, tx, u, "staff.decision", id, status, next, reason); e != nil {
		return e
	}
	if requester != "" && requester != u.ID {
		if e = s.workflowNotice(ctx, tx, requester, "staff request decision", "/admin/account-requests/"); e != nil {
			return e
		}
	}
	if e = tx.Commit(ctx); e != nil {
		return e
	}
	s.message(w, "Review recorded. Current status: "+next+".")
	return nil
}

func (s *Server) claimStaff(w http.ResponseWriter, r *http.Request) error {
	if r.Method != "POST" {
		return bad(405, "Use POST to accept an invitation.")
	}
	if e := s.limit(r, "staff-claim", 8, time.Hour); e != nil {
		return e
	}
	var d struct {
		Token, Password string
		Policy          bool
	}
	if e := readJSON(w, r, &d); e != nil {
		return e
	}
	if len(d.Token) != 43 || !d.Policy {
		return bad(400, "Use a valid invitation and accept the staff privacy and conduct policy.")
	}
	ctx := r.Context()
	tx, e := s.DB.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	if _, e = tx.Exec(ctx, "SELECT pg_advisory_xact_lock(17290345)"); e != nil {
		return e
	}
	if e = s.expireStaff(ctx, tx); e != nil {
		return e
	}
	var id, em, name, base string
	if e = tx.QueryRow(ctx, "SELECT id::text,email,name,coalesce(base_role,'') FROM staff_requests WHERE token_hash=$1 AND status='INVITED' AND expires_at>now() FOR UPDATE", digest(d.Token)).Scan(&id, &em, &name, &base); e != nil {
		return bad(400, "This invitation is invalid, expired or already accepted.")
	}
	var uid, role string
	e = tx.QueryRow(ctx, "SELECT id::text,role FROM users WHERE email=$1 AND NOT suspended", em).Scan(&uid, &role)
	created := false
	if e == pgx.ErrNoRows {
		var exists bool
		if e = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM users WHERE email=$1)", em).Scan(&exists); e != nil {
			return e
		}
		if exists {
			return bad(409, "This account requires a separate suspension review.")
		}
		if base != "" {
			return bad(409, "The approved account is no longer available. Request a new invitation.")
		}
		if len(d.Password) < 16 || len(d.Password) > 128 {
			return bad(400, "Choose your own password of 16–128 characters.")
		}
		if e = tx.QueryRow(ctx, "INSERT INTO users(email,name,password_hash,email_verified)VALUES($1,$2,$3,true) RETURNING id::text", em, name, auth.Hash(d.Password)).Scan(&uid); e != nil {
			return e
		}
		role = "user"
		created = true
	} else if e != nil {
		return e
	} else {
		u, e := s.authorize(r)
		if e != nil || u.ID != uid {
			return bad(403, "Sign in with the invited email address before accepting this invitation.")
		}
		if e = activeSession(ctx, tx, r, uid); e != nil {
			return e
		}
		if base != "" && role != base {
			return bad(409, "The account role changed. A new approval is required.")
		}
		if len(d.Password) > 0 {
			return bad(400, "Your existing password is preserved. Accept without entering a new password.")
		}
		if _, e = tx.Exec(ctx, "UPDATE users SET email_verified=true WHERE id=$1", uid); e != nil {
			return e
		}
	}
	if _, e = tx.Exec(ctx, "UPDATE staff_requests SET status='ACCEPTED',token_hash=NULL,target_user=$2,base_role=$3,policy_accepted_at=now(),updated_at=now() WHERE id=$1", id, uid, role); e != nil {
		return e
	}
	if e = audit(ctx, tx, User{ID: uid}, "staff.invitation-accepted", id, "INVITED", "ACCEPTED", "Email-matched single-use invitation and staff privacy/conduct policy accepted"); e != nil {
		return e
	}
	if e = tx.Commit(ctx); e != nil {
		return e
	}
	if created {
		if e = s.session(w, r, uid); e != nil {
			return e
		}
	}
	s.message(w, "Invitation accepted. Set up your authenticator in account security, then activate your approved role.")
	return nil
}

func (s *Server) activateStaff(w http.ResponseWriter, r *http.Request, path string) error {
	u, e := s.authorize(r)
	if e != nil {
		return e
	}
	ctx := r.Context()
	if path == "users/me/staff-invitations" && r.Method == "GET" {
		rows, e := s.DB.Query(ctx, "SELECT "+staffFields+" FROM staff_requests r WHERE r.target_user=$1 AND r.status='ACCEPTED' AND r.expires_at>now() ORDER BY r.created_at", u.ID)
		if e != nil {
			return e
		}
		return rawRows(w, rows, "items")
	}
	id := strings.TrimSuffix(strings.TrimPrefix(path, "users/me/staff-invitations/"), "/activate")
	if !UUID(id) || !strings.HasSuffix(path, "/activate") || r.Method != "POST" {
		return bad(404, "Invitation not found.")
	}
	if !u.Verified || !u.MFA || time.Since(u.Reauth) > 15*time.Minute {
		return bad(403, "Confirm your email, authenticator and current password in account security first.")
	}
	tx, e := s.DB.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	if _, e = tx.Exec(ctx, "SELECT pg_advisory_xact_lock(17290345)"); e != nil {
		return e
	}
	if e = s.expireStaff(ctx, tx); e != nil {
		return e
	}
	if e = activeSession(ctx, tx, r, u.ID); e != nil {
		return e
	}
	var role, base string
	var scope []byte
	if e = tx.QueryRow(ctx, "SELECT role,base_role,scope FROM staff_requests WHERE id=$1 AND target_user=$2 AND status='ACCEPTED' AND policy_accepted_at IS NOT NULL AND expires_at>now() FOR UPDATE", id, u.ID).Scan(&role, &base, &scope); e != nil {
		return bad(409, "This accepted invitation is no longer available.")
	}
	var current string
	if e = tx.QueryRow(ctx, "SELECT role FROM users WHERE id=$1 AND NOT suspended AND email_verified FOR UPDATE", u.ID).Scan(&current); e != nil {
		return bad(409, "The account is no longer eligible.")
	}
	if current != base {
		return bad(409, "The account role changed. A new approval is required.")
	}
	var enabled bool
	if e = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM user_mfa WHERE user_id=$1 AND enabled)", u.ID).Scan(&enabled); e != nil {
		return e
	}
	if !enabled {
		return bad(403, "Enroll an authenticator before activating staff access.")
	}
	if role == "super_admin" {
		var eligible, votes int
		if e = tx.QueryRow(ctx, "SELECT count(*) FROM users WHERE role='super_admin' AND email_verified AND NOT suspended").Scan(&eligible); e != nil {
			return e
		}
		if e = tx.QueryRow(ctx, "SELECT count(*) FROM staff_request_decisions d JOIN users u ON u.id=d.reviewer JOIN staff_requests r ON r.id=d.request_id WHERE request_id=$1 AND d.review_round=r.review_round AND decision='APPROVED' AND u.role='super_admin' AND u.email_verified AND NOT u.suspended", id).Scan(&votes); e != nil {
			return e
		}
		required := 1
		if eligible >= 2 {
			required = 2
		}
		if votes < required {
			return bad(409, "The appointment needs approval from two currently eligible super administrators before activation.")
		}
		result, e := tx.Exec(ctx, "UPDATE super_admin_seats SET user_id=$2,request_id=NULL WHERE request_id=$1", id, u.ID)
		if e != nil {
			return e
		}
		if result.RowsAffected() != 1 {
			return bad(409, "The reserved super-administrator seat is no longer available.")
		}
	}
	if _, e = tx.Exec(ctx, "UPDATE users SET role=$2 WHERE id=$1", u.ID, role); e != nil {
		return e
	}
	if _, e = tx.Exec(ctx, "INSERT INTO staff_scopes(user_id,scope,request_id)VALUES($1,$2,$3)ON CONFLICT(user_id)DO UPDATE SET scope=excluded.scope,request_id=excluded.request_id", u.ID, scope, id); e != nil {
		return e
	}
	if _, e = tx.Exec(ctx, "UPDATE staff_requests SET status='ACTIVE',updated_at=now() WHERE id=$1", id); e != nil {
		return e
	}
	if e = audit(ctx, tx, u, "staff.activated", id, base, role, "Approved invitation, email ownership, MFA enrollment and staff policies verified; existing sessions revoked"); e != nil {
		return e
	}
	if e = tx.Commit(ctx); e != nil {
		return e
	}
	s.clearCookie(w)
	s.message(w, "Staff access activated. Sign in again and confirm your authenticator to continue.")
	return nil
}

func (s *Server) staffStatus(w http.ResponseWriter, r *http.Request, u User, id string) error {
	if !UUID(id) || id == u.ID {
		return bad(409, "Staff cannot suspend or reactivate themselves.")
	}
	var d struct {
		Suspended bool
		Reason    string
	}
	if e := readJSON(w, r, &d); e != nil {
		return e
	}
	if !textLength(d.Reason, 15, 2000) {
		return bad(400, "Provide a reason of 15–2,000 characters.")
	}
	ctx := r.Context()
	tx, e := s.staffTransaction(r, u, true)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	var role string
	var previous bool
	if e = tx.QueryRow(ctx, "SELECT role,suspended FROM users WHERE id=$1 AND role<>'user' FOR UPDATE", id).Scan(&role, &previous); e != nil {
		return bad(404, "Staff account not found.")
	}
	if previous == d.Suspended {
		return bad(409, "The account already has this status.")
	}
	if role == "super_admin" {
		var count int
		if e = tx.QueryRow(ctx, "SELECT count(*) FROM users WHERE role='super_admin' AND NOT suspended AND id<>$1", id).Scan(&count); e != nil {
			return e
		}
		if d.Suspended && count == 0 {
			return bad(409, "Preserve the last recoverable super administrator.")
		}
		if !d.Suspended {
			var seats int
			if e = tx.QueryRow(ctx, "SELECT count(*) FROM super_admin_seats").Scan(&seats); e != nil {
				return e
			}
			if seats >= 3 {
				return bad(409, "Release a reserved seat before reactivating this super administrator.")
			}
		}
	}
	if _, e = tx.Exec(ctx, "UPDATE users SET suspended=$2 WHERE id=$1", id, d.Suspended); e != nil {
		return e
	}
	if e = audit(ctx, tx, u, "staff.status", id, "", "", d.Reason); e != nil {
		return e
	}
	if e = tx.Commit(ctx); e != nil {
		return e
	}
	s.message(w, "Staff status updated and affected sessions revoked.")
	return nil
}

func (s *Server) notificationInbox(w http.ResponseWriter, r *http.Request, path string) error {
	u, e := s.authorize(r)
	if e != nil {
		return e
	}
	if path == "users/me/notifications" && r.Method == "GET" {
		limit, offset, e := pageBounds(r)
		if e != nil {
			return e
		}
		rows, e := s.DB.Query(r.Context(), "SELECT to_jsonb(n)-'user_id' FROM notifications n WHERE user_id=$1 ORDER BY created_at DESC,id LIMIT $2 OFFSET $3", u.ID, limit, offset)
		if e != nil {
			return e
		}
		return rawRows(w, rows, "items")
	}
	id := strings.TrimSuffix(strings.TrimPrefix(path, "users/me/notifications/"), "/read")
	if !UUID(id) || !strings.HasSuffix(path, "/read") || r.Method != "POST" {
		return bad(404, "Notification not found.")
	}
	result, e := s.DB.Exec(r.Context(), "UPDATE notifications SET read_at=coalesce(read_at,now()) WHERE id=$1 AND user_id=$2", id, u.ID)
	if e != nil {
		return e
	}
	if result.RowsAffected() != 1 {
		return bad(404, "Notification not found.")
	}
	s.message(w, "Notification marked as read.")
	return nil
}
