package platform

import (
	"net/http"
	"reachaid/api/internal/directory"
	"strings"
)

func (s *Server) safety(w http.ResponseWriter, r *http.Request, path string, u User) (bool, error) {
	if path == "admin/listings" && r.Method == "GET" {
		rows, e := s.DB.Query(r.Context(), "SELECT jsonb_build_object('id',s.id,'name',s.name,'organization',o.name,'status',s.trust_status,'publication_status',s.publication_status,'created_at',s.created_at) FROM services s JOIN organizations o ON o.id=s.organization_id WHERE s.is_demo=$1 ORDER BY s.updated_at DESC LIMIT 100", s.Config.Demo)
		if e != nil {
			return true, e
		}
		return true, rawRows(w, rows, "items")
	}
	if !strings.HasPrefix(path, "admin/listings/") || !strings.HasSuffix(path, "/safety") || r.Method != "POST" {
		return false, nil
	}
	id := strings.TrimSuffix(strings.TrimPrefix(path, "admin/listings/"), "/safety")
	if !UUID(id) {
		return true, bad(404, "Listing not found.")
	}
	var d struct{ Status, Reason string }
	if e := readJSON(w, r, &d); e != nil {
		return true, e
	}
	if (d.Status != "disputed" && d.Status != "suspended" && d.Status != "needs-reconfirmation") || directory.Required(d.Reason, 15, 2000) != nil {
		return true, bad(400, "Choose a safety restriction and document its reason.")
	}
	tx, e := s.DB.Begin(r.Context())
	if e != nil {
		return true, e
	}
	defer tx.Rollback(r.Context())
	var org, previous string
	if e = tx.QueryRow(r.Context(), "SELECT organization_id::text,trust_status FROM services WHERE id=$1 AND is_demo=$2 FOR UPDATE", id, s.Config.Demo).Scan(&org, &previous); e != nil {
		return true, bad(404, "Listing not found.")
	}
	if e = independent(r, tx, u.ID, "", org); e != nil {
		return true, e
	}
	if _, e = tx.Exec(r.Context(), "UPDATE services SET trust_status=$2,publication_status=CASE WHEN $2 IN('disputed','suspended') THEN 'suspended' ELSE 'draft' END,last_availability_at=NULL,version=version+1,updated_at=now() WHERE id=$1", id, d.Status); e != nil {
		return true, e
	}
	if _, e = tx.Exec(r.Context(), "INSERT INTO audit_logs(actor,action,resource_id,previous_state,new_state,reason)VALUES($1,'listing.safety-restriction',$2,$3,$4,$5)", u.ID, id, previous, d.Status, d.Reason); e != nil {
		return true, e
	}
	if e = tx.Commit(r.Context()); e != nil {
		return true, e
	}
	s.message(w, "Listing restricted. A new independent verification is required before publication.")
	return true, nil
}
