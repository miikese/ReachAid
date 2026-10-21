package platform

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
)

func textLength(value string, min, max int) bool {
	n := utf8.RuneCountInString(strings.TrimSpace(value))
	return n >= min && n <= max
}

func pageBounds(r *http.Request) (int, int, error) {
	limit, offset := 25, 0
	var e error
	if v := r.URL.Query().Get("limit"); v != "" {
		limit, e = strconv.Atoi(v)
		if e != nil {
			return 0, 0, bad(400, "Invalid page size.")
		}
	}
	if v := r.URL.Query().Get("offset"); v != "" {
		offset, e = strconv.Atoi(v)
		if e != nil {
			return 0, 0, bad(400, "Invalid page offset.")
		}
	}
	if limit < 1 || limit > 100 || offset < 0 || offset > 100000 {
		return 0, 0, bad(400, "Use a page size of 1–100 and an offset of 0–100,000.")
	}
	return limit, offset, nil
}

// Recheck role and session inside the mutation transaction. Staff operations
// share the same lock as seat allocation, suspension and role changes.
func (s *Server) staffTransaction(r *http.Request, u User, super bool) (pgx.Tx, error) {
	ctx := r.Context()
	tx, e := s.DB.Begin(ctx)
	if e != nil {
		return nil, e
	}
	fail := func(e error) (pgx.Tx, error) { tx.Rollback(ctx); return nil, e }
	if _, e = tx.Exec(ctx, "SELECT pg_advisory_xact_lock(17290345)"); e != nil {
		return fail(e)
	}
	var role string
	if e = tx.QueryRow(ctx, "SELECT role FROM users WHERE id=$1 AND NOT suspended FOR SHARE", u.ID).Scan(&role); e != nil {
		return fail(bad(403, "Your staff access is no longer active."))
	}
	if (super && role != "super_admin") || (!super && role != "admin" && role != "super_admin") {
		return fail(bad(403, "This action requires an authorized administrator."))
	}
	if e = activeSession(ctx, tx, r, u.ID); e != nil {
		return fail(e)
	}
	return tx, nil
}

func audit(ctx context.Context, tx pgx.Tx, u User, action, id, previous, next, reason string) error {
	_, e := tx.Exec(ctx, "INSERT INTO audit_logs(actor,action,resource_id,previous_state,new_state,reason) VALUES($1,$2,$3,$4,$5,$6)", u.ID, action, id, previous, next, reason)
	return e
}

func (s *Server) workflowNotice(ctx context.Context, tx pgx.Tx, user, kind, href string) error {
	if user == "" {
		return nil
	}
	if _, e := tx.Exec(ctx, "INSERT INTO notifications(user_id,kind,href)VALUES($1,$2,$3)", user, kind, href); e != nil {
		return e
	}
	return s.enqueue(ctx, tx, user, kind, mailPayload{Subject: "ReachAid account update", Text: "There is an update in your ReachAid account. Sign in to review it: " + s.Config.Origin + href + "\n\nPrivate case information is not included in email notifications."})
}

func (s *Server) notifySuperAdmins(ctx context.Context, tx pgx.Tx, exclude, kind, href string) error {
	rows, e := tx.Query(ctx, "SELECT id::text FROM users WHERE role='super_admin' AND email_verified AND NOT suspended AND id<>$1", exclude)
	if e != nil {
		return e
	}
	ids := []string{}
	for rows.Next() {
		var id string
		if e = rows.Scan(&id); e != nil {
			rows.Close()
			return e
		}
		ids = append(ids, id)
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return e
	}
	for _, id := range ids {
		if e = s.workflowNotice(ctx, tx, id, kind, href); e != nil {
			return e
		}
	}
	return nil
}

func (s *Server) expireStaff(ctx context.Context, tx pgx.Tx) error {
	if _, e := tx.Exec(ctx, "UPDATE mail_outbox SET status='expired',payload='{}' WHERE dedup_key IN(SELECT 'staff-invite/'||id::text FROM staff_requests WHERE expires_at<=now()) AND status IN('captured','pending','sending')"); e != nil {
		return e
	}
	if _, e := tx.Exec(ctx, "DELETE FROM super_admin_seats WHERE request_id IN(SELECT id FROM staff_requests WHERE expires_at<=now() AND status IN('PENDING_SUPER_ADMIN_REVIEW','NEEDS_INFORMATION','INVITED','ACCEPTED'))"); e != nil {
		return e
	}
	_, e := tx.Exec(ctx, "UPDATE staff_requests SET status='EXPIRED',token_hash=NULL,updated_at=now() WHERE expires_at<=now() AND status IN('PENDING_SUPER_ADMIN_REVIEW','NEEDS_INFORMATION','INVITED','ACCEPTED')")
	return e
}

// ExpireStaffRequests lets the existing operator cleanup schedule release
// unused reservations and erase expired invitation mail without new API access.
func (s *Server) ExpireStaffRequests(ctx context.Context) error {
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
	return tx.Commit(ctx)
}
