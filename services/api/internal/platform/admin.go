package platform

import (
	"net/http"
	reportpolicy "reachaid/api/internal/reports"
	"reachaid/api/internal/verification"
	"strings"
	"time"
)

func (s *Server) admin(w http.ResponseWriter, r *http.Request, path string) error {
	roles := []string{"admin", "super_admin"}
	if strings.HasPrefix(path, "admin/verification-requests") || strings.HasPrefix(path, "admin/claims") || strings.HasPrefix(path, "admin/change-requests") || strings.HasPrefix(path, "admin/transfers") || strings.HasPrefix(path, "admin/appeals") {
		roles = append(roles, "verification_officer")
	}
	if strings.HasPrefix(path, "admin/listing-reports") {
		roles = append(roles, "moderator")
	}
	u, e := s.authorize(r, roles...)
	if e != nil {
		return e
	}
	if e = s.privileged(r, u); e != nil {
		return e
	}
	if (path == "admin/users" || path == "admin/audit-logs") && u.Role != "super_admin" {
		return bad(403, "Platform account oversight and audit logs require a super administrator.")
	}
	ctx := r.Context()
	if handled, e := s.safety(w, r, path, u); handled {
		return e
	}
	if handled, e := s.appeals(w, r, path, u); handled {
		return e
	}
	if handled, e := s.team(w, r, path, u); handled {
		return e
	}
	if handled, e := s.claims(w, r, path, u); handled {
		return e
	}
	if handled, e := s.changes(w, r, path, u); handled {
		return e
	}
	if handled, e := s.operations(w, r, path, u); handled {
		return e
	}
	if path == "admin/overview" && r.Method == "GET" {
		var total, verified, stale, pending, reports int
		e = s.DB.QueryRow(ctx, "SELECT count(*),count(*)FILTER(WHERE trust_status='verified' AND review_due_at>now()),count(*)FILTER(WHERE review_due_at<now()),count(*)FILTER(WHERE trust_status='under-review') FROM services WHERE is_demo=$1", s.Config.Demo).Scan(&total, &verified, &stale, &pending)
		if e != nil {
			return e
		}
		if e = s.DB.QueryRow(ctx, "SELECT count(*) FROM listing_reports WHERE status IN('submitted','triaged','under-review')").Scan(&reports); e != nil {
			return e
		}
		rows, e := s.DB.Query(ctx, "SELECT jsonb_build_object('city',city,'category',category,'listings',count(*),'verified',count(*)FILTER(WHERE trust_status='verified' AND review_due_at>now())) FROM services WHERE is_demo=$1 AND publication_status='published' GROUP BY city,category HAVING count(*)>=5 ORDER BY city,category", s.Config.Demo)
		if e != nil {
			return e
		}
		defer rows.Close()
		coverage := []any{}
		for rows.Next() {
			var raw any
			if e = rows.Scan(&raw); e != nil {
				return e
			}
			coverage = append(coverage, raw)
		}
		respond(w, 200, map[string]any{"total": total, "verified": verified, "stale": stale, "pending": pending, "reports": reports, "coverage": coverage, "minimum_group_size": 5, "preliminary": true, "demo_mode": s.Config.Demo})
		return rows.Err()
	}
	if path == "admin/users" && r.Method == "GET" {
		rows, e := s.DB.Query(ctx, "SELECT jsonb_build_object('id',id,'name',name,'email',email,'role',role,'email_verified',email_verified,'created_at',created_at) FROM users ORDER BY created_at DESC LIMIT 100")
		if e != nil {
			return e
		}
		return rawRows(w, rows, "items")
	}
	if path == "admin/audit-logs" && r.Method == "GET" {
		rows, e := s.DB.Query(ctx, "SELECT to_jsonb(a) FROM audit_logs a ORDER BY created_at DESC LIMIT 100")
		if e != nil {
			return e
		}
		return rawRows(w, rows, "items")
	}
	if path == "admin/verification-requests" && r.Method == "GET" {
		rows, e := s.DB.Query(ctx, "SELECT jsonb_build_object('id',v.id,'service_id',v.service_id,'organization_id',v.organization_id,'name',s.name,'status',v.status,'source_category',v.source_category,'evidence_url',v.evidence_url,'private_note',v.private_note,'created_at',v.created_at) FROM verification_requests v JOIN services s ON s.id=v.service_id WHERE s.is_demo=$1 ORDER BY v.created_at LIMIT 100", s.Config.Demo)
		if e != nil {
			return e
		}
		return rawRows(w, rows, "items")
	}
	if strings.HasPrefix(path, "admin/verification-requests/") && strings.HasSuffix(path, "/decision") && r.Method == "POST" {
		id := strings.TrimSuffix(strings.TrimPrefix(path, "admin/verification-requests/"), "/decision")
		if !UUID(id) {
			return bad(404, "Review not found.")
		}
		var d reviewDecision
		if e = readJSON(w, r, &d); e != nil {
			return e
		}
		if d.Decision == "approved" && !d.IndependentlyChecked {
			return bad(400, "Confirm that you independently checked the evidence.")
		}
		tx, e := s.DB.Begin(ctx)
		if e != nil {
			return e
		}
		defer tx.Rollback(ctx)
		var org, service, submitter, status, assigned string
		if e = tx.QueryRow(ctx, "SELECT organization_id::text FROM verification_requests WHERE id=$1", id).Scan(&org); e != nil {
			return bad(404, "Review not found.")
		}
		var orgStatus string
		if e = tx.QueryRow(ctx, "SELECT publication_status FROM organizations WHERE id=$1 AND is_demo=$2 FOR UPDATE", org, s.Config.Demo).Scan(&orgStatus); e != nil {
			return bad(404, "Organization not found.")
		}
		if orgStatus == "suspended" && d.Decision == "approved" {
			return bad(409, "Suspended organizations require a separate safety investigation before publication.")
		}
		e = tx.QueryRow(ctx, "SELECT organization_id::text,service_id::text,coalesce(submitted_by::text,''),status,coalesce(assigned_to::text,'') FROM verification_requests WHERE id=$1 AND EXISTS(SELECT 1 FROM services s WHERE s.id=service_id AND s.is_demo=$2) FOR UPDATE", id, s.Config.Demo).Scan(&org, &service, &submitter, &status, &assigned)
		if e != nil {
			return bad(404, "Review not found.")
		}
		if assigned != "" && assigned != u.ID {
			return bad(409, "Only the assigned reviewer may decide this request. Ask an administrator to reassign it.")
		}
		var member bool
		if e = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM organization_memberships WHERE organization_id=$1 AND user_id=$2)", org, u.ID).Scan(&member); e != nil {
			return e
		}
		if e = independent(r, tx, u.ID, submitter, org); e != nil {
			return e
		}
		if e = verification.Decision(status, d.Decision, d.Reason, u.ID, submitter, member); e != nil {
			return bad(409, e.Error())
		}
		var previous string
		if e = tx.QueryRow(ctx, "SELECT trust_status FROM services WHERE id=$1 FOR UPDATE", service).Scan(&previous); e != nil {
			return e
		}
		if _, e = tx.Exec(ctx, "UPDATE verification_requests SET status=$2,decision_reason=$3,reviewed_by=$4,reviewed_at=now() WHERE id=$1", id, d.Decision, d.Reason, u.ID); e != nil {
			return e
		}
		next := "unverified"
		if d.Decision == "approved" {
			if e = s.recordConfirmations(r, tx, service, u.ID, d); e != nil {
				return e
			}
			next = "verified"
			_, e = tx.Exec(ctx, "UPDATE services SET trust_status='verified',publication_status='published',last_verified_at=now(),review_due_at=$2,source_category='Independent review',updated_at=now(),version=version+1 WHERE id=$1", service, verification.Due(time.Now(), s.Config.FreshnessDays))
			if e == nil {
				_, e = tx.Exec(ctx, "UPDATE organizations SET publication_status='published',updated_at=now() WHERE id=$1", org)
			}
		} else {
			_, e = tx.Exec(ctx, "UPDATE services SET trust_status='unverified',publication_status='draft',last_availability_at=NULL,updated_at=now(),version=version+1 WHERE id=$1", service)
		}
		if e != nil {
			return e
		}
		if _, e = tx.Exec(ctx, "INSERT INTO audit_logs(actor,action,resource_id,previous_state,new_state,reason)VALUES($1,'verification.decision',$2,$3,$4,$5)", u.ID, service, previous, next, d.Reason); e != nil {
			return e
		}
		if e = s.notify(ctx, tx, submitter, "verification decision"); e != nil {
			return e
		}
		if e = tx.Commit(ctx); e != nil {
			return e
		}
		s.message(w, "Independent review recorded.")
		return nil
	}
	if path == "admin/listing-reports" && r.Method == "GET" {
		rows, e := s.DB.Query(ctx, "SELECT jsonb_build_object('id',r.id,'service_id',r.service_id,'name',s.name,'category',r.category,'description',r.description,'status',r.status,'resolution',r.resolution,'created_at',r.created_at) FROM listing_reports r JOIN services s ON s.id=r.service_id WHERE s.is_demo=$1 ORDER BY (r.status='submitted') DESC,r.created_at LIMIT 100", s.Config.Demo)
		if e != nil {
			return e
		}
		return rawRows(w, rows, "items")
	}
	if strings.HasPrefix(path, "admin/listing-reports/") && strings.HasSuffix(path, "/resolution") && r.Method == "POST" {
		id := strings.TrimSuffix(strings.TrimPrefix(path, "admin/listing-reports/"), "/resolution")
		if !UUID(id) {
			return bad(404, "Report not found.")
		}
		var d struct{ Status, Reason string }
		if e = readJSON(w, r, &d); e != nil {
			return e
		}
		if len([]rune(d.Reason)) < 15 || len(d.Reason) > 2000 {
			return bad(400, "Add a resolution reason of 15–2,000 characters.")
		}
		tx, e := s.DB.Begin(ctx)
		if e != nil {
			return e
		}
		defer tx.Rollback(ctx)
		var current string
		if e = tx.QueryRow(ctx, "SELECT status FROM listing_reports WHERE id=$1 FOR UPDATE", id).Scan(&current); e != nil {
			return bad(404, "Report not found.")
		}
		if !reportpolicy.Transition(current, d.Status) {
			return bad(409, "This report transition is not allowed.")
		}
		if _, e = tx.Exec(ctx, "UPDATE listing_reports SET status=$2,resolution=$3,assigned_to=$4,resolved_at=CASE WHEN $2 IN('resolved','rejected','duplicate')THEN now() ELSE NULL END WHERE id=$1", id, d.Status, d.Reason, u.ID); e != nil {
			return e
		}
		if _, e = tx.Exec(ctx, "INSERT INTO audit_logs(actor,action,resource_id,previous_state,new_state,reason)VALUES($1,'report.resolution',$2,$3,$4,$5)", u.ID, id, current, d.Status, d.Reason); e != nil {
			return e
		}
		if e = tx.Commit(ctx); e != nil {
			return e
		}
		s.message(w, "Report decision saved. Public listing data has not been changed automatically.")
		return nil
	}
	return bad(404, "This administrative operation is not available.")
}
