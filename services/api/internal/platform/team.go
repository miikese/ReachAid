package platform

import (
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"reachaid/api/internal/auth"
	"reachaid/api/internal/directory"
	"reachaid/api/internal/verification"
)

func (s *Server) owner(r *http.Request, tx pgx.Tx, user, org string) error {
	if !UUID(org) {
		return bad(404, "Organization not found.")
	}
	var owner bool
	if _, e := tx.Exec(r.Context(), "SELECT id FROM organizations WHERE id=$1 FOR UPDATE", org); e != nil {
		return e
	}
	if e := tx.QueryRow(r.Context(), "SELECT EXISTS(SELECT 1 FROM organization_memberships m JOIN organizations o ON o.id=m.organization_id WHERE m.organization_id=$1 AND m.user_id=$2 AND m.role='owner' AND o.is_demo=$3 AND o.publication_status<>'suspended')", org, user, s.Config.Demo).Scan(&owner); e != nil {
		return e
	}
	if !owner {
		return bad(403, "Only the current organization owner can manage this team.")
	}
	return nil
}
func (s *Server) team(w http.ResponseWriter, r *http.Request, path string, u User) (bool, error) {
	ctx := r.Context()
	if path == "provider/team" && r.Method == "GET" {
		org := r.URL.Query().Get("organization_id")
		if !UUID(org) {
			return true, bad(400, "Choose an organization.")
		}
		tx, e := s.DB.Begin(ctx)
		if e != nil {
			return true, e
		}
		defer tx.Rollback(ctx)
		if e = s.owner(r, tx, u.ID, org); e != nil {
			return true, e
		}
		rows, e := tx.Query(ctx, `SELECT jsonb_build_object('id',u.id,'name',u.name,'email',u.email,'role',m.role) FROM organization_memberships m JOIN users u ON u.id=m.user_id WHERE m.organization_id=$1 ORDER BY m.role,u.name`, org)
		if e != nil {
			return true, e
		}
		return true, rawRows(w, rows, "items")
	}
	if path == "provider/invitations" && r.Method == "GET" {
		org := r.URL.Query().Get("organization_id")
		tx, e := s.DB.Begin(ctx)
		if e != nil {
			return true, e
		}
		defer tx.Rollback(ctx)
		if e = s.owner(r, tx, u.ID, org); e != nil {
			return true, e
		}
		rows, e := tx.Query(ctx, "SELECT jsonb_build_object('id',i.id,'name',u.name,'email',u.email,'role',i.role,'status',CASE WHEN i.expires_at<=now() AND i.status='pending' THEN 'expired' ELSE i.status END,'expires_at',i.expires_at) FROM organization_invitations i JOIN users u ON u.id=i.invited_user WHERE i.organization_id=$1 ORDER BY i.created_at DESC LIMIT 100", org)
		if e != nil {
			return true, e
		}
		return true, rawRows(w, rows, "items")
	}
	if strings.HasPrefix(path, "provider/invitations/") && strings.HasSuffix(path, "/revoke") && r.Method == "POST" {
		id := strings.TrimSuffix(strings.TrimPrefix(path, "provider/invitations/"), "/revoke")
		if !UUID(id) {
			return true, bad(404, "Invitation not found.")
		}
		var d struct {
			OrganizationID string `json:"organization_id"`
		}
		if e := readJSON(w, r, &d); e != nil {
			return true, e
		}
		if time.Since(u.Reauth) > 15*time.Minute {
			return true, bad(403, "Confirm your password before revoking an invitation.")
		}
		tx, e := s.DB.Begin(ctx)
		if e != nil {
			return true, e
		}
		defer tx.Rollback(ctx)
		if e = s.owner(r, tx, u.ID, d.OrganizationID); e != nil {
			return true, e
		}
		result, e := tx.Exec(ctx, "UPDATE organization_invitations SET status='revoked' WHERE id=$1 AND organization_id=$2 AND status='pending'", id, d.OrganizationID)
		if e != nil {
			return true, e
		}
		if result.RowsAffected() != 1 {
			return true, bad(409, "Invitation is no longer pending.")
		}
		if _, e = tx.Exec(ctx, "UPDATE mail_outbox SET status='expired',payload='{}' WHERE dedup_key=$1 AND status IN('captured','pending','sending')", "team-invite/"+id); e != nil {
			return true, e
		}
		if _, e = tx.Exec(ctx, "INSERT INTO audit_logs(actor,action,resource_id,reason)VALUES($1,'team.invitation-revoked',$2,'Current owner revoked a pending invitation')", u.ID, d.OrganizationID); e != nil {
			return true, e
		}
		if e = tx.Commit(ctx); e != nil {
			return true, e
		}
		s.message(w, "Invitation revoked.")
		return true, nil
	}
	if path == "provider/transfers" && r.Method == "GET" {
		rows, e := s.DB.Query(ctx, `SELECT jsonb_build_object('id',t.id,'name',o.name,'status',t.status,'decision_reason',t.decision_reason,'requires_your_consent',t.recipient=$1 AND t.status='awaiting-consent','can_cancel',t.requested_by=$1 AND t.status IN('awaiting-consent','submitted'),'created_at',t.created_at) FROM ownership_transfers t JOIN organizations o ON o.id=t.organization_id WHERE (t.requested_by=$1 OR t.recipient=$1) AND o.is_demo=$2 ORDER BY t.created_at DESC LIMIT 100`, u.ID, s.Config.Demo)
		if e != nil {
			return true, e
		}
		return true, rawRows(w, rows, "items")
	}
	if path == "provider/invitations/accept" && r.Method == "POST" {
		if !u.Verified {
			return true, bad(403, "Confirm your email before joining an organization.")
		}
		var d struct{ Token string }
		if e := readJSON(w, r, &d); e != nil {
			return true, e
		}
		if len(d.Token) != 43 {
			return true, bad(400, "Invitation is invalid or expired.")
		}
		tx, e := s.DB.Begin(ctx)
		if e != nil {
			return true, e
		}
		defer tx.Rollback(ctx)
		var id, org, role string
		if e = tx.QueryRow(ctx, "SELECT i.id::text,i.organization_id::text,i.role FROM organization_invitations i JOIN organizations o ON o.id=i.organization_id WHERE i.token_hash=$1 AND i.invited_user=$2 AND i.status='pending' AND i.expires_at>now() AND o.is_demo=$3 AND o.publication_status<>'suspended'", digest(d.Token), u.ID, s.Config.Demo).Scan(&id, &org, &role); e != nil {
			return true, bad(400, "Invitation is invalid or expired.")
		}
		if _, e = tx.Exec(ctx, "SELECT id FROM organizations WHERE id=$1 FOR UPDATE", org); e != nil {
			return true, e
		}
		result, e := tx.Exec(ctx, "UPDATE organization_invitations SET status='accepted' WHERE id=$1 AND status='pending' AND expires_at>now()", id)
		if e != nil {
			return true, e
		}
		if result.RowsAffected() != 1 {
			return true, bad(409, "Invitation was already used or revoked.")
		}
		if _, e = tx.Exec(ctx, "INSERT INTO organization_memberships(user_id,organization_id,role)VALUES($1,$2,$3)ON CONFLICT DO NOTHING", u.ID, org, role); e != nil {
			return true, e
		}
		if _, e = tx.Exec(ctx, "INSERT INTO audit_logs(actor,action,resource_id,reason)VALUES($1,'team.invitation-accepted',$2,'Email-matched invitation accepted')", u.ID, org); e != nil {
			return true, e
		}
		if e = tx.Commit(ctx); e != nil {
			return true, e
		}
		s.message(w, "Invitation accepted.")
		return true, nil
	}
	if path == "provider/team/invite" && r.Method == "POST" {
		if !u.Verified || time.Since(u.Reauth) > 15*time.Minute {
			return true, bad(403, "Confirm your email and password in account security before managing staff.")
		}
		var d struct {
			OrganizationID string `json:"organization_id"`
			Email, Role    string
		}
		if e := readJSON(w, r, &d); e != nil {
			return true, e
		}
		em, valid := email(d.Email)
		if !valid || (d.Role != "editor" && d.Role != "viewer") {
			return true, bad(400, "Choose a registered account email and an editor or viewer role.")
		}
		if e := s.limit(r, "team-invite-"+u.ID, 5, time.Hour); e != nil {
			return true, e
		}
		tx, e := s.DB.Begin(ctx)
		if e != nil {
			return true, e
		}
		defer tx.Rollback(ctx)
		if e = s.owner(r, tx, u.ID, d.OrganizationID); e != nil {
			return true, e
		}
		var target string
		if e = tx.QueryRow(ctx, "SELECT id::text FROM users WHERE email=$1 AND email_verified AND NOT suspended", em).Scan(&target); e != nil {
			return true, bad(400, "Ask the staff member to create an account and verify their email first.")
		}
		var exists bool
		if e = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM organization_memberships WHERE organization_id=$1 AND user_id=$2)", d.OrganizationID, target).Scan(&exists); e != nil {
			return true, e
		}
		if exists {
			return true, bad(409, "This account is already a team member.")
		}
		if _, e = tx.Exec(ctx, "UPDATE organization_invitations SET status='revoked' WHERE organization_id=$1 AND invited_user=$2 AND status='pending' AND expires_at<=now()", d.OrganizationID, target); e != nil {
			return true, e
		}
		token := auth.Token()
		var id string
		if e = tx.QueryRow(ctx, "INSERT INTO organization_invitations(organization_id,invited_by,invited_user,role,token_hash)VALUES($1,$2,$3,$4,$5)ON CONFLICT DO NOTHING RETURNING id::text", d.OrganizationID, u.ID, target, d.Role, digest(token)).Scan(&id); e == pgx.ErrNoRows {
			return true, bad(409, "A pending invitation already exists.")
		} else if e != nil {
			return true, e
		}
		link := s.Config.Origin + "/provider/?invitation=" + token
		if e = s.enqueue(ctx, tx, target, "team invitation", mailPayload{Subject: "ReachAid organization invitation", URL: link, Text: "You have been invited to an organization team. Sign in with your invited account to accept: " + link + "\n\nThe invitation expires in seven days. Ignore it if unexpected."}); e != nil {
			return true, e
		}
		if _, e = tx.Exec(ctx, "UPDATE mail_outbox SET dedup_key=$1 WHERE user_id=$2 AND kind='team invitation' AND payload->>'url'=$3", "team-invite/"+id, target, link); e != nil {
			return true, e
		}
		if _, e = tx.Exec(ctx, "INSERT INTO audit_logs(actor,action,resource_id,reason)VALUES($1,'team.invited',$2,'Role-limited invitation queued')", u.ID, d.OrganizationID); e != nil {
			return true, e
		}
		if e = tx.Commit(ctx); e != nil {
			return true, e
		}
		respond(w, 201, map[string]string{"id": id, "message": "Invitation queued for the registered staff member. Access begins only after acceptance."})
		return true, nil
	}
	if path == "provider/team/role" && r.Method == "POST" {
		if time.Since(u.Reauth) > 15*time.Minute {
			return true, bad(403, "Confirm your password again before changing team access.")
		}
		var d struct {
			OrganizationID string `json:"organization_id"`
			UserID         string `json:"user_id"`
			Role           string
		}
		if e := readJSON(w, r, &d); e != nil {
			return true, e
		}
		if !UUID(d.UserID) || (d.Role != "editor" && d.Role != "viewer" && d.Role != "remove") {
			return true, bad(400, "Choose a team member and supported role.")
		}
		tx, e := s.DB.Begin(ctx)
		if e != nil {
			return true, e
		}
		defer tx.Rollback(ctx)
		if e = s.owner(r, tx, u.ID, d.OrganizationID); e != nil {
			return true, e
		}
		var previous string
		if e = tx.QueryRow(ctx, "SELECT role FROM organization_memberships WHERE organization_id=$1 AND user_id=$2", d.OrganizationID, d.UserID).Scan(&previous); e != nil {
			return true, bad(404, "Team member not found.")
		}
		if previous == "owner" {
			return true, bad(409, "Owner changes require a recipient-approved and independently reviewed transfer.")
		}
		if d.Role == "remove" {
			_, e = tx.Exec(ctx, "DELETE FROM organization_memberships WHERE organization_id=$1 AND user_id=$2", d.OrganizationID, d.UserID)
		} else {
			_, e = tx.Exec(ctx, "UPDATE organization_memberships SET role=$3 WHERE organization_id=$1 AND user_id=$2", d.OrganizationID, d.UserID, d.Role)
		}
		if e != nil {
			return true, e
		}
		if _, e = tx.Exec(ctx, "INSERT INTO audit_logs(actor,action,resource_id,previous_state,new_state,reason)VALUES($1,'team.role-changed',$2,$3,$4,'Current owner changed scoped team access')", u.ID, d.OrganizationID, previous, d.Role); e != nil {
			return true, e
		}
		if e = s.notify(ctx, tx, d.UserID, "team access change"); e != nil {
			return true, e
		}
		if e = tx.Commit(ctx); e != nil {
			return true, e
		}
		s.message(w, "Team access updated.")
		return true, nil
	}
	if path == "provider/transfers" && r.Method == "POST" {
		if time.Since(u.Reauth) > 15*time.Minute {
			return true, bad(403, "Confirm your password again before requesting an ownership transfer.")
		}
		var d struct {
			OrganizationID string `json:"organization_id"`
			Recipient      string `json:"recipient_id"`
			Reason         string
		}
		if e := readJSON(w, r, &d); e != nil {
			return true, e
		}
		if !UUID(d.Recipient) || d.Recipient == u.ID || directory.Required(d.Reason, 15, 2000) != nil {
			return true, bad(400, "Choose another team member and document the transfer reason.")
		}
		tx, e := s.DB.Begin(ctx)
		if e != nil {
			return true, e
		}
		defer tx.Rollback(ctx)
		if e = s.owner(r, tx, u.ID, d.OrganizationID); e != nil {
			return true, e
		}
		var eligible bool
		if e = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM organization_memberships m JOIN users u ON u.id=m.user_id WHERE m.organization_id=$1 AND m.user_id=$2 AND u.email_verified AND NOT u.suspended)", d.OrganizationID, d.Recipient).Scan(&eligible); e != nil {
			return true, e
		}
		if !eligible {
			return true, bad(400, "Recipient must be an active, verified member of this organization.")
		}
		var id string
		if e = tx.QueryRow(ctx, "INSERT INTO ownership_transfers(organization_id,requested_by,recipient,reason)VALUES($1,$2,$3,$4)ON CONFLICT DO NOTHING RETURNING id::text", d.OrganizationID, u.ID, d.Recipient, d.Reason).Scan(&id); e == pgx.ErrNoRows {
			return true, bad(409, "This organization already has a pending transfer.")
		} else if e != nil {
			return true, e
		}
		if e = s.notify(ctx, tx, d.Recipient, "ownership transfer request"); e != nil {
			return true, e
		}
		if e = tx.Commit(ctx); e != nil {
			return true, e
		}
		respond(w, 201, map[string]string{"id": id, "message": "Transfer requested. Recipient consent and independent review are required."})
		return true, nil
	}
	if strings.HasPrefix(path, "provider/transfers/") && strings.HasSuffix(path, "/consent") && r.Method == "POST" {
		id := strings.TrimSuffix(strings.TrimPrefix(path, "provider/transfers/"), "/consent")
		if !UUID(id) {
			return true, bad(404, "Transfer not found.")
		}
		if !u.Verified || time.Since(u.Reauth) > 15*time.Minute {
			return true, bad(403, "Confirm your email and password before accepting an ownership transfer.")
		}
		result, e := s.DB.Exec(ctx, "UPDATE ownership_transfers SET status='submitted' WHERE id=$1 AND recipient=$2 AND status='awaiting-consent' AND created_at>now()-interval '7 days'", id, u.ID)
		if e != nil {
			return true, e
		}
		if result.RowsAffected() != 1 {
			return true, bad(409, "Transfer unavailable, expired or already accepted.")
		}
		s.message(w, "Consent recorded. Ownership remains unchanged until independent review.")
		return true, nil
	}
	if strings.HasPrefix(path, "provider/transfers/") && strings.HasSuffix(path, "/cancel") && r.Method == "POST" {
		id := strings.TrimSuffix(strings.TrimPrefix(path, "provider/transfers/"), "/cancel")
		if !UUID(id) {
			return true, bad(404, "Transfer not found.")
		}
		if time.Since(u.Reauth) > 15*time.Minute {
			return true, bad(403, "Confirm your password before cancelling a transfer.")
		}
		tx, e := s.DB.Begin(ctx)
		if e != nil {
			return true, e
		}
		defer tx.Rollback(ctx)
		var org string
		if e = tx.QueryRow(ctx, "SELECT organization_id::text FROM ownership_transfers WHERE id=$1 AND requested_by=$2", id, u.ID).Scan(&org); e != nil {
			return true, bad(404, "Transfer not found.")
		}
		if e = s.owner(r, tx, u.ID, org); e != nil {
			return true, e
		}
		result, e := tx.Exec(ctx, "UPDATE ownership_transfers SET status='rejected',decision_reason='Cancelled by the requesting owner' WHERE id=$1 AND status IN('awaiting-consent','submitted')", id)
		if e != nil {
			return true, e
		}
		if result.RowsAffected() != 1 {
			return true, bad(409, "Transfer is no longer pending.")
		}
		if _, e = tx.Exec(ctx, "INSERT INTO audit_logs(actor,action,resource_id,reason)VALUES($1,'ownership.transfer-cancelled',$2,'Requesting owner cancelled the proposed transfer')", u.ID, org); e != nil {
			return true, e
		}
		if e = tx.Commit(ctx); e != nil {
			return true, e
		}
		s.message(w, "Transfer request cancelled. Ownership is unchanged.")
		return true, nil
	}
	if path == "admin/transfers" && r.Method == "GET" {
		rows, e := s.DB.Query(ctx, `SELECT jsonb_build_object('id',t.id,'name',o.name,'status',t.status,'reason',t.reason,'decision_reason',t.decision_reason,'created_at',t.created_at) FROM ownership_transfers t JOIN organizations o ON o.id=t.organization_id WHERE o.is_demo=$1 ORDER BY t.created_at DESC LIMIT 100`, s.Config.Demo)
		if e != nil {
			return true, e
		}
		return true, rawRows(w, rows, "items")
	}
	if strings.HasPrefix(path, "admin/transfers/") && strings.HasSuffix(path, "/decision") && r.Method == "POST" {
		id := strings.TrimSuffix(strings.TrimPrefix(path, "admin/transfers/"), "/decision")
		if !UUID(id) {
			return true, bad(404, "Transfer not found.")
		}
		var d reviewDecision
		if e := readJSON(w, r, &d); e != nil {
			return true, e
		}
		if d.Decision == "approved" && !d.IndependentlyChecked {
			return true, bad(400, "Independently check both parties before approving a transfer.")
		}
		tx, e := s.DB.Begin(ctx)
		if e != nil {
			return true, e
		}
		defer tx.Rollback(ctx)
		var org, from, to, status string
		if e = tx.QueryRow(ctx, "SELECT t.organization_id::text FROM ownership_transfers t JOIN organizations o ON o.id=t.organization_id WHERE t.id=$1 AND o.is_demo=$2", id, s.Config.Demo).Scan(&org); e != nil {
			return true, bad(404, "Transfer not found.")
		}
		if _, e = tx.Exec(ctx, "SELECT id FROM organizations WHERE id=$1 FOR UPDATE", org); e != nil {
			return true, e
		}
		if e = tx.QueryRow(ctx, "SELECT coalesce(requested_by::text,''),coalesce(recipient::text,''),status FROM ownership_transfers WHERE id=$1 FOR UPDATE", id).Scan(&from, &to, &status); e != nil {
			return true, e
		}
		if e = verification.Decision(status, d.Decision, d.Reason, u.ID, from, false); e != nil {
			return true, bad(409, e.Error())
		}
		if e = independent(r, tx, u.ID, from, org); e != nil {
			return true, e
		}
		if to == u.ID {
			return true, bad(409, "A transfer recipient cannot review their own transfer.")
		}
		if d.Decision == "approved" {
			var eligibleUser string
			if e = tx.QueryRow(ctx, "SELECT id::text FROM users WHERE id=$1 AND email_verified AND NOT suspended FOR UPDATE", to).Scan(&eligibleUser); e != nil {
				return true, bad(409, "Recipient is no longer eligible.")
			}

			if e = s.owner(r, tx, from, org); e != nil {
				return true, e
			}
			var eligible bool
			if e = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM organization_memberships m JOIN users u ON u.id=m.user_id WHERE m.organization_id=$1 AND m.user_id=$2 AND u.email_verified AND NOT u.suspended)", org, to).Scan(&eligible); e != nil {
				return true, e
			}
			if !eligible {
				return true, bad(409, "Transfer recipient is no longer eligible.")
			}
			if _, e = tx.Exec(ctx, "UPDATE organization_invitations SET status='revoked' WHERE organization_id=$1 AND status='pending'", org); e != nil {
				return true, e
			}
			if _, e = tx.Exec(ctx, "UPDATE mail_outbox SET status='expired',payload='{}' WHERE status IN('captured','pending','sending') AND dedup_key IN(SELECT 'team-invite/'||id::text FROM organization_invitations WHERE organization_id=$1)", org); e != nil {
				return true, e
			}
			if _, e = tx.Exec(ctx, "UPDATE organization_memberships SET role=CASE WHEN user_id=$2 THEN 'editor' WHEN user_id=$3 THEN 'owner' ELSE role END WHERE organization_id=$1 AND user_id IN($2,$3)", org, from, to); e != nil {
				return true, e
			}
		}
		if _, e = tx.Exec(ctx, "UPDATE ownership_transfers SET status=$2,decision_reason=$3,reviewed_by=$4,reviewed_at=now() WHERE id=$1", id, d.Decision, d.Reason, u.ID); e != nil {
			return true, e
		}
		if _, e = tx.Exec(ctx, "INSERT INTO audit_logs(actor,action,resource_id,previous_state,new_state,reason)VALUES($1,'ownership.transfer',$2,$3,$4,$5)", u.ID, org, status, d.Decision, d.Reason); e != nil {
			return true, e
		}
		if e = s.notify(ctx, tx, from, "ownership transfer decision"); e != nil {
			return true, e
		}
		if e = s.notify(ctx, tx, to, "ownership transfer decision"); e != nil {
			return true, e
		}
		if e = tx.Commit(ctx); e != nil {
			return true, e
		}
		s.message(w, "Ownership transfer decision recorded.")
		return true, nil
	}
	return false, nil
}
