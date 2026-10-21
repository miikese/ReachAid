package platform

import (
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"reachaid/api/internal/directory"
	"reachaid/api/internal/verification"
)

func (s *Server) appeals(w http.ResponseWriter, r *http.Request, path string, u User) (bool, error) {
	ctx := r.Context()
	if path == "provider/appeals" && r.Method == "GET" {
		rows, e := s.DB.Query(ctx, `SELECT jsonb_build_object('id',a.id,'name',s.name,'status',a.status,'decision_reason',a.decision_reason,'created_at',a.created_at) FROM verification_appeals a JOIN verification_requests v ON v.id=a.request_id JOIN services s ON s.id=v.service_id WHERE a.submitted_by=$1 AND s.is_demo=$2 ORDER BY a.created_at DESC LIMIT 100`, u.ID, s.Config.Demo)
		if e != nil {
			return true, e
		}
		return true, rawRows(w, rows, "items")
	}
	if path == "provider/appeals" && r.Method == "POST" {
		var d struct {
			RequestID   string `json:"request_id"`
			Reason      string
			EvidenceURL string `json:"evidence_url"`
		}
		if e := readJSON(w, r, &d); e != nil {
			return true, e
		}
		if !UUID(d.RequestID) || directory.Required(d.Reason, 15, 2000) != nil || d.EvidenceURL == "" || !directory.SafeURL(d.EvidenceURL) || len(d.EvidenceURL) > 1000 {
			return true, bad(400, "Choose a reviewed request and provide a reason and HTTPS evidence reference.")
		}
		tx, e := s.DB.Begin(ctx)
		if e != nil {
			return true, e
		}
		defer tx.Rollback(ctx)
		var org, status string
		if e = tx.QueryRow(ctx, "SELECT v.organization_id::text,v.status FROM verification_requests v JOIN services s ON s.id=v.service_id WHERE v.id=$1 AND s.is_demo=$2 FOR UPDATE OF v", d.RequestID, s.Config.Demo).Scan(&org, &status); e != nil {
			return true, bad(404, "Verification request not found.")
		}
		if !u.Verified || !s.member(r, u.ID, org) {
			return true, bad(403, "You cannot appeal another organization's verification.")
		}
		if status != "rejected" && status != "needs-information" {
			return true, bad(409, "Appeals require a rejected request or a request for more information.")
		}
		var id string
		if e = tx.QueryRow(ctx, "INSERT INTO verification_appeals(request_id,submitted_by,reason,evidence_url)VALUES($1,$2,$3,$4)ON CONFLICT DO NOTHING RETURNING id::text", d.RequestID, u.ID, d.Reason, d.EvidenceURL).Scan(&id); e == pgx.ErrNoRows {
			return true, bad(409, "This verification request already has a pending appeal.")
		} else if e != nil {
			return true, e
		}
		if e = s.notify(ctx, tx, u.ID, "verification appeal submission"); e != nil {
			return true, e
		}
		if e = tx.Commit(ctx); e != nil {
			return true, e
		}
		respond(w, 201, map[string]string{"id": id, "message": "Appeal submitted to an independent reviewer. Verification status is unchanged."})
		return true, nil
	}
	if path == "admin/appeals" && r.Method == "GET" {
		rows, e := s.DB.Query(ctx, `SELECT jsonb_build_object('id',a.id,'name',s.name,'status',a.status,'reason',a.reason,'evidence_url',a.evidence_url,'decision_reason',a.decision_reason,'created_at',a.created_at) FROM verification_appeals a JOIN verification_requests v ON v.id=a.request_id JOIN services s ON s.id=v.service_id WHERE s.is_demo=$1 ORDER BY (a.status='submitted') DESC,a.created_at LIMIT 100`, s.Config.Demo)
		if e != nil {
			return true, e
		}
		return true, rawRows(w, rows, "items")
	}
	if strings.HasPrefix(path, "admin/appeals/") && strings.HasSuffix(path, "/decision") && r.Method == "POST" {
		id := strings.TrimSuffix(strings.TrimPrefix(path, "admin/appeals/"), "/decision")
		if !UUID(id) {
			return true, bad(404, "Appeal not found.")
		}
		var d reviewDecision
		if e := readJSON(w, r, &d); e != nil {
			return true, e
		}
		tx, e := s.DB.Begin(ctx)
		if e != nil {
			return true, e
		}
		defer tx.Rollback(ctx)
		var org, request, submitter, previousReviewer, status string
		if e = tx.QueryRow(ctx, "SELECT v.organization_id::text,v.id::text FROM verification_appeals a JOIN verification_requests v ON v.id=a.request_id JOIN services s ON s.id=v.service_id WHERE a.id=$1 AND s.is_demo=$2", id, s.Config.Demo).Scan(&org, &request); e != nil {
			return true, bad(404, "Appeal not found.")
		}
		if _, e = tx.Exec(ctx, "SELECT id FROM organizations WHERE id=$1 FOR UPDATE", org); e != nil {
			return true, e
		}
		if e = tx.QueryRow(ctx, "SELECT coalesce(a.submitted_by::text,''),coalesce(v.reviewed_by::text,''),a.status FROM verification_appeals a JOIN verification_requests v ON v.id=a.request_id WHERE a.id=$1 FOR UPDATE OF a,v", id).Scan(&submitter, &previousReviewer, &status); e != nil {
			return true, e
		}
		if e = verification.Decision(status, d.Decision, d.Reason, u.ID, submitter, false); e != nil {
			return true, bad(409, e.Error())
		}
		if e = independent(r, tx, u.ID, submitter, org); e != nil {
			return true, e
		}
		if previousReviewer == u.ID {
			return true, bad(409, "A different reviewer must decide an appeal of your decision.")
		}
		if d.Decision == "approved" {
			if !d.IndependentlyChecked {
				return true, bad(400, "Independently check the appeal before reopening review.")
			}
			var pending bool
			if e = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM verification_requests a JOIN verification_requests b ON a.service_id=b.service_id WHERE b.id=$1 AND a.status='submitted' AND a.id<>b.id)", request).Scan(&pending); e != nil {
				return true, e
			}
			if pending {
				return true, bad(409, "A newer verification request is already pending; review it first.")
			}
			result, e := tx.Exec(ctx, "UPDATE verification_requests SET status='submitted',assigned_to=$2 WHERE id=$1 AND status IN('rejected','needs-information')", request, u.ID)
			if e != nil {
				return true, e
			}
			if result.RowsAffected() != 1 {
				return true, bad(409, "The original request is no longer eligible to reopen.")
			}
		}
		if _, e = tx.Exec(ctx, "UPDATE verification_appeals SET status=$2,decision_reason=$3,reviewed_by=$4,reviewed_at=now() WHERE id=$1", id, d.Decision, d.Reason, u.ID); e != nil {
			return true, e
		}
		if _, e = tx.Exec(ctx, "INSERT INTO audit_logs(actor,action,resource_id,previous_state,new_state,reason)VALUES($1,'verification.appeal',$2,$3,$4,$5)", u.ID, request, status, d.Decision, d.Reason); e != nil {
			return true, e
		}
		if e = s.notify(ctx, tx, submitter, "verification appeal decision"); e != nil {
			return true, e
		}
		if e = tx.Commit(ctx); e != nil {
			return true, e
		}
		s.message(w, "Appeal decision recorded. An accepted appeal reopens review and does not publish or verify information.")
		return true, nil
	}
	if strings.HasPrefix(path, "admin/verification-requests/") && strings.HasSuffix(path, "/assignment") && r.Method == "POST" {
		id := strings.TrimSuffix(strings.TrimPrefix(path, "admin/verification-requests/"), "/assignment")
		if !UUID(id) {
			return true, bad(404, "Review not found.")
		}
		var d struct {
			Reviewer string `json:"reviewer_id"`
		}
		if e := readJSON(w, r, &d); e != nil {
			return true, e
		}
		if !UUID(d.Reviewer) || (u.Role == "verification_officer" && d.Reviewer != u.ID) {
			return true, bad(403, "Officers may assign only themselves; administrators can assign another reviewer.")
		}
		tx, e := s.DB.Begin(ctx)
		if e != nil {
			return true, e
		}
		defer tx.Rollback(ctx)
		var org, submitter string
		if e = tx.QueryRow(ctx, "SELECT v.organization_id::text,coalesce(v.submitted_by::text,'') FROM verification_requests v JOIN services s ON s.id=v.service_id WHERE v.id=$1 AND v.status='submitted' AND s.is_demo=$2 FOR UPDATE OF v", id, s.Config.Demo).Scan(&org, &submitter); e != nil {
			return true, bad(404, "Pending review not found.")
		}
		var eligible bool
		if e = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM users WHERE id=$1 AND role IN('verification_officer','admin','super_admin') AND email_verified AND NOT suspended)", d.Reviewer).Scan(&eligible); e != nil {
			return true, e
		}
		if !eligible {
			return true, bad(400, "Choose an active verified reviewer.")
		}
		if e = independent(r, tx, d.Reviewer, submitter, org); e != nil {
			return true, e
		}
		if u.Role == "verification_officer" {
			var assigned string
			if e = tx.QueryRow(ctx, "SELECT coalesce(assigned_to::text,'') FROM verification_requests WHERE id=$1", id).Scan(&assigned); e != nil {
				return true, e
			}
			if assigned != "" && assigned != u.ID {
				return true, bad(409, "This request is assigned to another reviewer.")
			}
		}
		if _, e = tx.Exec(ctx, "UPDATE verification_requests SET assigned_to=$2 WHERE id=$1", id, d.Reviewer); e != nil {
			return true, e
		}
		if _, e = tx.Exec(ctx, "INSERT INTO audit_logs(actor,action,resource_id,reason)VALUES($1,'verification.assigned',$2,'Independent eligible reviewer assigned')", u.ID, id); e != nil {
			return true, e
		}
		if e = tx.Commit(ctx); e != nil {
			return true, e
		}
		s.message(w, "Reviewer assignment saved.")
		return true, nil
	}
	return false, nil
}
