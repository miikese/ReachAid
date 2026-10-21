package platform

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

var complaintTransitions = map[string][]string{
	"SUBMITTED":      {"PENDING_REVIEW", "UNDER_REVIEW", "REJECTED", "ESCALATED"},
	"PENDING_REVIEW": {"UNDER_REVIEW", "REJECTED", "ESCALATED"},
	"UNDER_REVIEW":   {"IN_PROGRESS", "AWAITING_USER", "REJECTED", "ESCALATED"},
	"ASSIGNED":       {"IN_PROGRESS", "UNDER_REVIEW", "AWAITING_USER", "REJECTED", "ESCALATED"},
	"IN_PROGRESS":    {"AWAITING_USER", "RESOLVED", "REJECTED", "ESCALATED"},
	"AWAITING_USER":  {"IN_PROGRESS", "RESOLVED", "ESCALATED"},
	"RESOLVED":       {"CLOSED"},
	"ESCALATED":      {"UNDER_REVIEW"},
}

func complaintTransition(from, to string, super bool) bool {
	if super && (from == "RESOLVED" || from == "CLOSED" || from == "REJECTED") && to == "UNDER_REVIEW" {
		return true
	}
	if from == "ESCALATED" && !super {
		return false
	}
	for _, v := range complaintTransitions[from] {
		if v == to {
			return true
		}
	}
	return false
}

const complaintSummary = `jsonb_build_object('id',c.id,'reference',c.reference,'title',c.title,'category',c.category,'location',c.location,'status',c.status,'priority',c.priority,'assigned_to',c.assigned_to,'version',c.version,'created_at',c.created_at,'updated_at',c.updated_at,'due_at',c.due_at)`

func (s *Server) complaintRoutes(w http.ResponseWriter, r *http.Request, path string) (bool, error) {
	staff := strings.HasPrefix(path, "admin/complaints") || strings.HasPrefix(path, "super-admin/complaints")
	categoryAdmin := path == "super-admin/complaint-categories"
	if path != "complaints" && !strings.HasPrefix(path, "complaints/") && !staff && !categoryAdmin {
		return false, nil
	}
	u, e := s.authorize(r)
	if e != nil {
		return true, e
	}
	super := strings.HasPrefix(path, "super-admin/")
	if staff || categoryAdmin {
		if u.Role != "super_admin" && (super || u.Role != "admin") {
			return true, bad(403, "This case queue is restricted to authorized administrators.")
		}
		if e = s.privileged(r, u); e != nil {
			return true, e
		}
	}
	ctx := r.Context()
	if path == "complaints/categories" && r.Method == "GET" {
		rows, e := s.DB.Query(ctx, "SELECT to_jsonb(c) FROM complaint_categories c WHERE active ORDER BY name")
		if e != nil {
			return true, e
		}
		return true, rawRows(w, rows, "items")
	}
	if categoryAdmin {
		return true, s.complaintCategories(w, r, u)
	}
	if path == "complaints" && r.Method == "POST" {
		return true, s.submitComplaint(w, r, u)
	}
	prefix := "complaints"
	if staff {
		if super {
			prefix = "super-admin/complaints"
		} else {
			prefix = "admin/complaints"
		}
	}
	if (path == prefix || path == "complaints/mine") && r.Method == "GET" {
		return true, s.listComplaints(w, r, u, staff, super)
	}
	suffix := strings.TrimPrefix(path, prefix+"/")
	parts := strings.Split(suffix, "/")
	if len(parts) > 2 || !UUID(parts[0]) {
		return true, bad(404, "Complaint not found.")
	}
	action := ""
	if len(parts) == 2 {
		action = parts[1]
	}
	id := parts[0]
	if r.Method == "GET" && (action == "" || action == "history") {
		return true, s.readComplaint(w, r, u, id, staff, super)
	}
	if r.Method == "POST" && action == "messages" && !staff {
		return true, s.changeComplaint(w, r, u, id, "reply", false, false)
	}
	if staff && ((r.Method == "PATCH" && action == "status") || (r.Method == "POST" && (action == "notes" || action == "messages" || action == "escalate" || action == "assign" || action == "reopen"))) {
		return true, s.changeComplaint(w, r, u, id, action, true, super)
	}
	return true, bad(404, "This complaint operation is unavailable.")
}

func (s *Server) submitComplaint(w http.ResponseWriter, r *http.Request, u User) error {
	if !u.Verified {
		return bad(403, "Confirm your email before submitting a private complaint.")
	}
	if e := s.limit(r, "complaint-"+u.ID, 6, time.Hour); e != nil {
		return e
	}
	var d struct {
		Title, Category, Description, Location string
		ServiceID                              string `json:"service_id"`
		IdempotencyKey                         string `json:"idempotency_key"`
		Consent                                bool
	}
	if e := readJSON(w, r, &d); e != nil {
		return e
	}
	d.Title = strings.TrimSpace(d.Title)
	d.Description = strings.TrimSpace(d.Description)
	d.Location = strings.TrimSpace(d.Location)
	if !textLength(d.Title, 5, 160) || !textLength(d.Description, 20, 8000) || !textLength(d.Location, 0, 200) || !UUID(d.IdempotencyKey) || (d.ServiceID != "" && !UUID(d.ServiceID)) || !d.Consent {
		return bad(400, "Provide a title, a description of 20–8,000 characters, a valid submission key and consent to private case handling.")
	}
	raw, _ := json.Marshal(d)
	inputDigest := digest(string(raw))
	ctx := r.Context()
	tx, e := s.DB.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	var eligible bool
	if e = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM complaint_categories WHERE id=$1 AND active)", d.Category).Scan(&eligible); e != nil {
		return e
	}
	if !eligible {
		return bad(400, "Choose an active complaint category.")
	}
	if d.ServiceID != "" {
		if e = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM services WHERE id=$1 AND publication_status='published' AND is_demo=$2)", d.ServiceID, s.Config.Demo).Scan(&eligible); e != nil {
			return e
		}
		if !eligible {
			return bad(400, "The related service is unavailable.")
		}
	}
	var id, reference string
	e = tx.QueryRow(ctx, "INSERT INTO complaints(user_id,title,category,description,location,service_id,idempotency_key,input_digest)VALUES($1,$2,$3,$4,$5,nullif($6,'')::uuid,$7,$8)ON CONFLICT(user_id,idempotency_key)DO NOTHING RETURNING id::text,reference", u.ID, d.Title, d.Category, d.Description, d.Location, d.ServiceID, d.IdempotencyKey, inputDigest).Scan(&id, &reference)
	if e == pgx.ErrNoRows {
		var previousDigest string
		if e = tx.QueryRow(ctx, "SELECT id::text,reference,input_digest FROM complaints WHERE user_id=$1 AND idempotency_key=$2", u.ID, d.IdempotencyKey).Scan(&id, &reference, &previousDigest); e != nil {
			return e
		}
		if previousDigest != inputDigest {
			return bad(409, "This submission key was already used for different details. Start a new complaint.")
		}
		respond(w, 200, map[string]string{"id": id, "reference": reference, "message": "Your complaint was already received."})
		return nil
	}
	if e != nil {
		return e
	}
	if _, e = tx.Exec(ctx, "INSERT INTO complaint_history(complaint_id,actor,action,status,reason)VALUES($1,$2,'submitted','SUBMITTED','Private complaint submitted')", id, u.ID); e != nil {
		return e
	}
	if e = audit(ctx, tx, u, "complaint.submitted", id, "", "SUBMITTED", "Private complaint submitted; case content excluded from audit"); e != nil {
		return e
	}
	if e = s.workflowNotice(ctx, tx, u.ID, "complaint received", "/dashboard/complaints/?case="+id); e != nil {
		return e
	}
	if e = tx.Commit(ctx); e != nil {
		return e
	}
	respond(w, 201, map[string]string{"id": id, "reference": reference, "message": "Your private complaint has been received. This is not emergency response."})
	return nil
}

func (s *Server) listComplaints(w http.ResponseWriter, r *http.Request, u User, staff, super bool) error {
	limit, offset, e := pageBounds(r)
	if e != nil {
		return e
	}
	q := r.URL.Query()
	overdue := q.Get("overdue")
	if overdue != "" && overdue != "true" && overdue != "false" {
		return bad(400, "Use true or false for the overdue filter.")
	}
	status, category, priority, location, search, assigned := q.Get("status"), q.Get("category"), q.Get("priority"), q.Get("location"), q.Get("q"), q.Get("assigned_to")
	for _, v := range []string{status, category, priority, location, search} {
		if !textLength(v, 0, 200) {
			return bad(400, "Filters are too long.")
		}
	}
	if assigned != "" && !UUID(assigned) {
		return bad(400, "Choose a valid administrator.")
	}
	ctx := r.Context()
	var tx pgx.Tx
	if staff {
		tx, e = s.staffTransaction(r, u, super)
	} else {
		tx, e = s.DB.Begin(ctx)
	}
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	if super {
		if e = audit(ctx, tx, u, "complaint.queue-viewed", u.ID, "", "", "Oversight of private complaint queue; summaries only"); e != nil {
			return e
		}
	}
	rows, e := tx.Query(ctx, "SELECT "+complaintSummary+` FROM complaints c WHERE
  (($1 AND (c.user_id=$2)) OR ($3 AND c.assigned_to=$2 AND c.user_id IS DISTINCT FROM $2
   AND NOT EXISTS(SELECT 1 FROM staff_scopes sc WHERE sc.user_id=$2 AND
    ((coalesce(sc.scope->>'category','')<>'' AND sc.scope->>'category'<>c.category) OR (coalesce(sc.scope->>'location','')<>'' AND lower(sc.scope->>'location')<>lower(c.location))))) OR $4)
  AND ($5='' OR c.status=$5) AND ($6='' OR c.category=$6) AND ($7='' OR c.priority=$7)
  AND ($8='' OR lower(c.location)=lower($8)) AND ($9='' OR strpos(lower(c.title||' '||c.reference),lower($9))>0)
  AND ($10='' OR c.assigned_to=nullif($10,'')::uuid)
	  AND (NOT $13 OR (c.due_at<now() AND c.status NOT IN('RESOLVED','CLOSED','REJECTED')))
	  ORDER BY c.created_at DESC,c.id LIMIT $11 OFFSET $12`, !staff, u.ID, staff && !super, super, status, category, priority, location, search, assigned, limit, offset, overdue == "true")
	if e != nil {
		return e
	}
	items := []json.RawMessage{}
	for rows.Next() {
		var raw json.RawMessage
		if e = rows.Scan(&raw); e != nil {
			rows.Close()
			return e
		}
		items = append(items, raw)
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return e
	}
	if e = tx.Commit(ctx); e != nil {
		return e
	}
	respond(w, 200, map[string]any{"items": items, "limit": limit, "offset": offset, "has_more": len(items) == limit})
	return nil
}

func (s *Server) complaintAccess(r *http.Request, tx pgx.Tx, u User, id string, staff, super bool) (string, string, string, int, error) {
	var owner, assigned, status string
	var version int
	e := tx.QueryRow(r.Context(), "SELECT coalesce(user_id::text,''),coalesce(assigned_to::text,''),status,version FROM complaints WHERE id=$1 FOR UPDATE", id).Scan(&owner, &assigned, &status, &version)
	if e == pgx.ErrNoRows {
		return "", "", "", 0, bad(404, "Complaint not found.")
	}
	if e != nil {
		return "", "", "", 0, e
	}
	if (!staff && owner != u.ID) || (staff && !super && (assigned != u.ID || owner == u.ID)) {
		return "", "", "", 0, bad(404, "Complaint not found.")
	}
	if staff && !super {
		var outside bool
		if e = tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM staff_scopes sc JOIN complaints c ON c.id=$1 WHERE sc.user_id=$2 AND ((coalesce(sc.scope->>'category','')<>'' AND sc.scope->>'category'<>c.category) OR (coalesce(sc.scope->>'location','')<>'' AND lower(sc.scope->>'location')<>lower(c.location))))`, id, u.ID).Scan(&outside); e != nil {
			return "", "", "", 0, e
		}
		if outside {
			return "", "", "", 0, bad(404, "Complaint not found.")
		}
	}
	if staff && owner == u.ID {
		return "", "", "", 0, bad(409, "Use your personal complaint dashboard. Another administrator must handle your case.")
	}
	return owner, assigned, status, version, nil
}

func (s *Server) readComplaint(w http.ResponseWriter, r *http.Request, u User, id string, staff, super bool) error {
	limit, offset, e := pageBounds(r)
	if e != nil {
		return e
	}
	ctx := r.Context()
	var tx pgx.Tx
	if staff {
		tx, e = s.staffTransaction(r, u, super)
	} else {
		tx, e = s.DB.Begin(ctx)
	}
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	if _, _, _, _, e = s.complaintAccess(r, tx, u, id, staff, super); e != nil {
		return e
	}
	if staff {
		purpose := r.URL.Query().Get("purpose")
		if !textLength(purpose, 15, 500) {
			return bad(400, "Record why you need to inspect this private case (15–500 characters).")
		}
		if e = audit(ctx, tx, u, "complaint.accessed", id, "", "", purpose); e != nil {
			return e
		}
	}
	var item json.RawMessage
	if e = tx.QueryRow(ctx, "SELECT "+complaintSummary+" || jsonb_build_object('description',c.description,'service_id',c.service_id) FROM complaints c WHERE id=$1", id).Scan(&item); e != nil {
		return e
	}
	messages := []json.RawMessage{}
	rows, e := tx.Query(ctx, `SELECT jsonb_build_object('id',m.id,'internal',m.internal,'body',m.body,'from_staff',m.author IS DISTINCT FROM c.user_id,'created_at',m.created_at) FROM complaint_messages m JOIN complaints c ON c.id=m.complaint_id WHERE m.complaint_id=$1 AND ($2 OR NOT m.internal) ORDER BY m.created_at DESC,m.id DESC LIMIT $3 OFFSET $4`, id, staff, limit, offset)
	if e != nil {
		return e
	}
	for rows.Next() {
		var raw json.RawMessage
		if e = rows.Scan(&raw); e != nil {
			rows.Close()
			return e
		}
		messages = append(messages, raw)
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return e
	}
	history := []json.RawMessage{}
	rows, e = tx.Query(ctx, "SELECT jsonb_build_object('id',id,'action',action,'previous_status',previous_status,'status',status,'reason',reason,'created_at',created_at) FROM complaint_history WHERE complaint_id=$1 ORDER BY created_at DESC,id DESC LIMIT $2 OFFSET $3", id, limit, offset)
	if e != nil {
		return e
	}
	for rows.Next() {
		var raw json.RawMessage
		if e = rows.Scan(&raw); e != nil {
			rows.Close()
			return e
		}
		history = append(history, raw)
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return e
	}
	if e = tx.Commit(ctx); e != nil {
		return e
	}
	slices.Reverse(messages)
	slices.Reverse(history)
	respond(w, 200, map[string]any{"complaint": item, "messages": messages, "history": history, "activity_offset": offset, "activity_limit": limit, "has_older_activity": len(messages) == limit || len(history) == limit})
	return nil
}

func (s *Server) changeComplaint(w http.ResponseWriter, r *http.Request, u User, id, action string, staff, super bool) error {
	if (action == "assign" || action == "reopen") && !super {
		return bad(403, "Only super administrators may assign, reassign or reopen a complaint.")
	}
	if e := s.limit(r, "complaint-action-"+u.ID, 60, time.Hour); e != nil {
		return e
	}
	var d struct {
		Body, Reason, Status, Priority string
		AssignedTo                     string `json:"assigned_to"`
		Version                        int
	}
	if e := readJSON(w, r, &d); e != nil {
		return e
	}
	if !textLength(d.Reason, 15, 2000) && action != "reply" && action != "notes" && action != "messages" {
		return bad(400, "Add a case decision reason of 15–2,000 characters. The complainant can read this reason.")
	}
	if (action == "reply" || action == "notes" || action == "messages") && !textLength(d.Body, 2, 4000) {
		return bad(400, "Write a message of 2–4,000 characters.")
	}
	ctx := r.Context()
	var tx pgx.Tx
	var e error
	if staff {
		tx, e = s.staffTransaction(r, u, super)
	} else {
		tx, e = s.DB.Begin(ctx)
	}
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	owner, assigned, status, version, e := s.complaintAccess(r, tx, u, id, staff, super)
	if e != nil {
		return e
	}
	if d.Version != version {
		return bad(409, "This case changed. Refresh the case before submitting your update.")
	}
	next := status
	switch action {
	case "reply", "notes", "messages":
		if status == "CLOSED" || status == "REJECTED" {
			return bad(409, "Ask an administrator to reopen this case before adding a message.")
		}
		internal := action == "notes"
		if _, e = tx.Exec(ctx, "INSERT INTO complaint_messages(complaint_id,author,internal,body)VALUES($1,$2,$3,$4)", id, u.ID, internal, strings.TrimSpace(d.Body)); e != nil {
			return e
		}
		if action == "reply" && status == "AWAITING_USER" {
			next = "IN_PROGRESS"
			d.Reason = "The complainant provided additional information."
		}
		if !internal {
			recipient := owner
			href := "/dashboard/complaints/?case=" + id
			if !staff {
				recipient = assigned
				href = "/admin/complaints/?case=" + id
			}
			if e = s.workflowNotice(ctx, tx, recipient, "complaint message", href); e != nil {
				return e
			}
		}
	case "assign":
		if !UUID(d.AssignedTo) || (d.Priority != "normal" && d.Priority != "high" && d.Priority != "urgent") {
			return bad(400, "Choose an eligible administrator and a priority.")
		}
		if status == "CLOSED" || status == "RESOLVED" || status == "REJECTED" {
			return bad(409, "Reopen the case before assigning it.")
		}
		var eligible bool
		if e = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users u LEFT JOIN staff_scopes sc ON sc.user_id=u.id JOIN complaints c ON c.id=$2 WHERE u.id=$1 AND u.role='admin' AND u.email_verified AND NOT u.suspended AND u.id IS DISTINCT FROM c.user_id AND (coalesce(sc.scope->>'category','')='' OR sc.scope->>'category'=c.category) AND (coalesce(sc.scope->>'location','')='' OR lower(sc.scope->>'location')=lower(c.location)))`, d.AssignedTo, id).Scan(&eligible); e != nil {
			return e
		}
		if !eligible {
			return bad(409, "The assignee must be an active administrator with the permitted category and location scope, independent of the complainant.")
		}
		if _, e = tx.Exec(ctx, "UPDATE complaints SET assigned_to=$2,priority=$3 WHERE id=$1", id, d.AssignedTo, d.Priority); e != nil {
			return e
		}
		next = "ASSIGNED"
		if e = s.workflowNotice(ctx, tx, d.AssignedTo, "complaint assignment", "/admin/complaints/?case="+id); e != nil {
			return e
		}
	case "status", "escalate", "reopen":
		next = d.Status
		if action == "escalate" {
			next = "ESCALATED"
		}
		if action == "reopen" {
			next = "UNDER_REVIEW"
		}
		if !complaintTransition(status, next, super) {
			return bad(409, "This case status transition is not allowed.")
		}
	}
	if _, e = tx.Exec(ctx, "UPDATE complaints SET status=$2,version=version+1,updated_at=now() WHERE id=$1", id, next); e != nil {
		return e
	}
	if action != "notes" && (next != status || action == "assign") {
		if _, e = tx.Exec(ctx, "INSERT INTO complaint_history(complaint_id,actor,action,previous_status,status,reason)VALUES($1,$2,$3,$4,$5,$6)", id, u.ID, action, status, next, d.Reason); e != nil {
			return e
		}
		if e = s.workflowNotice(ctx, tx, owner, "complaint status update", "/dashboard/complaints/?case="+id); e != nil {
			return e
		}
	}
	if next == "ESCALATED" && next != status {
		if e = s.notifySuperAdmins(ctx, tx, u.ID, "complaint escalation", "/super-admin/complaints/?case="+id); e != nil {
			return e
		}
	}
	if e = audit(ctx, tx, u, "complaint."+action, id, status, next, "Authorized private case action; content retained only in the case"); e != nil {
		return e
	}
	if e = tx.Commit(ctx); e != nil {
		return e
	}
	s.message(w, "Case update recorded. Administrative closure does not confirm that a real-world issue is resolved.")
	return nil
}

func (s *Server) complaintCategories(w http.ResponseWriter, r *http.Request, u User) error {
	if r.Method == "GET" {
		rows, e := s.DB.Query(r.Context(), "SELECT to_jsonb(c) FROM complaint_categories c ORDER BY name")
		if e != nil {
			return e
		}
		return rawRows(w, rows, "items")
	}
	if r.Method != "POST" || !u.MFA {
		return bad(403, "Confirm your authenticator before managing complaint categories.")
	}
	var d struct {
		ID, Name string
		Active   bool
	}
	if e := readJSON(w, r, &d); e != nil {
		return e
	}
	if !textLength(d.ID, 2, 50) || strings.ContainsAny(d.ID, " /\\") || !textLength(d.Name, 2, 100) {
		return bad(400, "Choose a short category ID and a display name of 2–100 characters.")
	}
	tx, e := s.staffTransaction(r, u, true)
	if e != nil {
		return e
	}
	defer tx.Rollback(r.Context())
	if _, e = tx.Exec(r.Context(), "INSERT INTO complaint_categories(id,name,active)VALUES($1,$2,$3)ON CONFLICT(id)DO UPDATE SET name=excluded.name,active=excluded.active", d.ID, d.Name, d.Active); e != nil {
		return e
	}
	if e = audit(r.Context(), tx, u, "complaint.category", u.ID, "", d.ID, "Complaint category configuration updated"); e != nil {
		return e
	}
	if e = tx.Commit(r.Context()); e != nil {
		return e
	}
	s.message(w, "Complaint category saved. Existing case history is preserved.")
	return nil
}
