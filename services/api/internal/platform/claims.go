package platform

import (
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"reachaid/api/internal/directory"
	"reachaid/api/internal/verification"
)

func independent(r *http.Request, tx pgx.Tx, reviewer, submitter, org string) error {
	var conflict bool
	e := tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM organization_memberships WHERE organization_id=$1 AND user_id=$2) OR EXISTS(SELECT 1 FROM organization_claims WHERE organization_id=$1 AND submitted_by=$2 AND status IN('submitted','approved')) OR EXISTS(SELECT 1 FROM audit_logs WHERE resource_id=$1 AND actor=$2 AND action IN('organization.created','team.invitation-accepted'))`, org, reviewer).Scan(&conflict)
	if e != nil {
		return e
	}
	if conflict || reviewer == submitter {
		return bad(409, "Reviewers cannot decide submissions for an organization they represent or claim.")
	}
	return nil
}
func (s *Server) claims(w http.ResponseWriter, r *http.Request, path string, u User) (bool, error) {
	ctx := r.Context()
	if path == "provider/organization-search" && r.Method == "GET" {
		q := strings.TrimSpace(r.URL.Query().Get("q"))
		if directory.Required(q, 3, 100) != nil {
			return true, bad(400, "Enter 3–100 characters of the facility name or identifier.")
		}
		rows, e := s.DB.Query(ctx, `SELECT jsonb_build_object('id',o.id,'name',o.name,'facility_identifier',o.facility_identifier,'facility_category',o.facility_category,'claimed',EXISTS(SELECT 1 FROM organization_memberships m WHERE m.organization_id=o.id AND m.role='owner')) FROM organizations o WHERE o.is_demo=$1 AND o.publication_status<>'suspended' AND (o.name ILIKE '%'||$2||'%' OR (o.facility_identifier<>'' AND o.facility_identifier=$2)) ORDER BY o.name,o.id LIMIT 20`, s.Config.Demo, q)
		if e != nil {
			return true, e
		}
		return true, rawRows(w, rows, "items")
	}
	if path == "provider/claims" && r.Method == "GET" {
		rows, e := s.DB.Query(ctx, `SELECT jsonb_build_object('id',c.id,'organization_id',c.organization_id,'name',o.name,'status',c.status,'decision_reason',c.decision_reason,'created_at',c.created_at) FROM organization_claims c JOIN organizations o ON o.id=c.organization_id WHERE c.submitted_by=$1 AND o.is_demo=$2 ORDER BY c.created_at DESC LIMIT 100`, u.ID, s.Config.Demo)
		if e != nil {
			return true, e
		}
		return true, rawRows(w, rows, "items")
	}
	if path == "provider/claims" && r.Method == "POST" {
		if !u.Verified {
			return true, bad(403, "Verify your email before requesting an organization membership.")
		}
		if e := s.limit(r, "claims-"+u.ID, 5, time.Hour); e != nil {
			return true, e
		}
		var d struct {
			OrganizationID string `json:"organization_id"`
			EvidenceURL    string `json:"evidence_url"`
			PrivateNote    string `json:"private_note"`
		}
		if e := readJSON(w, r, &d); e != nil {
			return true, e
		}
		if !UUID(d.OrganizationID) || d.EvidenceURL == "" || !directory.SafeURL(d.EvidenceURL) || len(d.EvidenceURL) > 1000 || directory.Required(d.PrivateNote, 15, 2000) != nil {
			return true, bad(400, "Supply an organization, HTTPS evidence reference and a note of 15–2,000 characters. Do not submit personal IDs or patient records.")
		}
		tx, e := s.DB.Begin(ctx)
		if e != nil {
			return true, e
		}
		defer tx.Rollback(ctx)
		var status string
		if e = tx.QueryRow(ctx, "SELECT publication_status FROM organizations WHERE id=$1 AND is_demo=$2 FOR UPDATE", d.OrganizationID, s.Config.Demo).Scan(&status); e != nil || status == "suspended" {
			return true, bad(404, "Organization is unavailable for claims.")
		}
		var member, owner, pending bool
		if e = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM organization_memberships WHERE organization_id=$1 AND user_id=$2),EXISTS(SELECT 1 FROM organization_memberships WHERE organization_id=$1 AND role='owner'),EXISTS(SELECT 1 FROM organization_claims WHERE organization_id=$1 AND submitted_by=$2 AND status='submitted')`, d.OrganizationID, u.ID).Scan(&member, &owner, &pending); e != nil {
			return true, e
		}
		if member || owner {
			return true, bad(409, "This organization already has an owner or membership. Contact the operator for a controlled transfer or invitation.")
		}
		if pending {
			return true, bad(409, "You already have a pending claim for this organization.")
		}
		var id string
		if e = tx.QueryRow(ctx, "INSERT INTO organization_claims(organization_id,submitted_by,evidence_url,private_note)VALUES($1,$2,$3,$4)RETURNING id::text", d.OrganizationID, u.ID, d.EvidenceURL, strings.TrimSpace(d.PrivateNote)).Scan(&id); e != nil {
			return true, e
		}
		if _, e = tx.Exec(ctx, "INSERT INTO audit_logs(actor,action,resource_id,reason)VALUES($1,'claim.submitted',$2,'Ownership claim queued for independent review')", u.ID, d.OrganizationID); e != nil {
			return true, e
		}
		if e = s.notify(ctx, tx, u.ID, "organization claim submission"); e != nil {
			return true, e
		}
		if e = tx.Commit(ctx); e != nil {
			return true, e
		}
		respond(w, 201, map[string]string{"id": id, "message": "Claim submitted. No membership is granted before an independent decision."})
		return true, nil
	}
	if path == "admin/claims" && r.Method == "GET" {
		rows, e := s.DB.Query(ctx, `SELECT jsonb_build_object('id',c.id,'organization_id',c.organization_id,'name',o.name,'status',c.status,'evidence_url',c.evidence_url,'private_note',c.private_note,'decision_reason',c.decision_reason,'created_at',c.created_at) FROM organization_claims c JOIN organizations o ON o.id=c.organization_id WHERE o.is_demo=$1 ORDER BY (c.status='submitted') DESC,c.created_at LIMIT 100`, s.Config.Demo)
		if e != nil {
			return true, e
		}
		return true, rawRows(w, rows, "items")
	}
	if strings.HasPrefix(path, "admin/claims/") && strings.HasSuffix(path, "/decision") && r.Method == "POST" {
		id := strings.TrimSuffix(strings.TrimPrefix(path, "admin/claims/"), "/decision")
		if !UUID(id) {
			return true, bad(404, "Claim not found.")
		}
		var d reviewDecision
		if e := readJSON(w, r, &d); e != nil {
			return true, e
		}
		if d.Decision == "approved" && !d.IndependentlyChecked {
			return true, bad(400, "Independently confirm ownership evidence before approval.")
		}
		tx, e := s.DB.Begin(ctx)
		if e != nil {
			return true, e
		}
		defer tx.Rollback(ctx)
		var org, submitter, status, orgStatus string
		if e = tx.QueryRow(ctx, "SELECT c.organization_id::text FROM organization_claims c JOIN organizations o ON o.id=c.organization_id WHERE c.id=$1 AND o.is_demo=$2", id, s.Config.Demo).Scan(&org); e != nil {
			return true, bad(404, "Claim not found.")
		}
		if e = tx.QueryRow(ctx, "SELECT publication_status FROM organizations WHERE id=$1 FOR UPDATE", org).Scan(&orgStatus); e != nil {
			return true, e
		}
		if e = tx.QueryRow(ctx, "SELECT coalesce(submitted_by::text,''),status FROM organization_claims WHERE id=$1 FOR UPDATE", id).Scan(&submitter, &status); e != nil {
			return true, e
		}
		if e = verification.Decision(status, d.Decision, d.Reason, u.ID, submitter, false); e != nil {
			return true, bad(409, e.Error())
		}
		if e = independent(r, tx, u.ID, submitter, org); e != nil {
			return true, e
		}
		if d.Decision == "approved" {
			if submitter == "" || orgStatus == "suspended" {
				return true, bad(409, "Claimant or organization is no longer eligible.")
			}
			var owner, eligible bool
			if e = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM organization_memberships WHERE organization_id=$1 AND role='owner'),EXISTS(SELECT 1 FROM users WHERE id=$2 AND email_verified AND NOT suspended)", org, submitter).Scan(&owner, &eligible); e != nil {
				return true, e
			}
			if owner || !eligible {
				return true, bad(409, "Another owner exists or the claimant is no longer eligible. Reject or investigate this claim.")
			}
			if _, e = tx.Exec(ctx, "INSERT INTO organization_memberships(user_id,organization_id,role)VALUES($1,$2,'owner')", submitter, org); e != nil {
				return true, e
			}
		}
		if _, e = tx.Exec(ctx, "UPDATE organization_claims SET status=$2,decision_reason=$3,reviewed_by=$4,reviewed_at=now() WHERE id=$1", id, d.Decision, d.Reason, u.ID); e != nil {
			return true, e
		}
		if _, e = tx.Exec(ctx, "INSERT INTO audit_logs(actor,action,resource_id,previous_state,new_state,reason)VALUES($1,'claim.decision',$2,$3,$4,$5)", u.ID, org, status, d.Decision, d.Reason); e != nil {
			return true, e
		}
		if e = s.notify(ctx, tx, submitter, "organization claim decision"); e != nil {
			return true, e
		}
		if e = tx.Commit(ctx); e != nil {
			return true, e
		}
		s.message(w, "Claim decision recorded. Ownership approval does not verify service information.")
		return true, nil
	}
	return false, nil
}

type reviewDecision struct {
	Decision, Reason     string
	IndependentlyChecked bool       `json:"independently_checked"`
	ConfirmedFields      []string   `json:"confirmed_fields"`
	ContactCheckedAt     *time.Time `json:"contact_checked_at"`
}
