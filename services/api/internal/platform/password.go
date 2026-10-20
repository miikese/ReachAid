package platform

import (
	"context"
	"net/http"

	"github.com/jackc/pgx/v5"
	"reachaid/api/internal/auth"
)

func (s *Server) changePassword(w http.ResponseWriter, r *http.Request, u User) error {
	var d struct {
		Password    string `json:"password"`
		NewPassword string `json:"new_password"`
	}
	if e := readJSON(w, r, &d); e != nil {
		return e
	}
	minimum := 12
	if privilegedRole(u.Role) {
		minimum = 16
	}
	if len(d.Password) > 128 || len(d.NewPassword) < minimum || len(d.NewPassword) > 128 || d.Password == d.NewPassword {
		return bad(400, "Choose a different password: at least 16 characters for operators, or 12 for other accounts, and at most 128.")
	}
	ctx := r.Context()
	tx, e := s.DB.BeginTx(ctx, pgx.TxOptions{})
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	var hash string
	if e = tx.QueryRow(ctx, "SELECT password_hash FROM users WHERE id=$1 FOR UPDATE", u.ID).Scan(&hash); e != nil {
		return e
	}
	if e = activeSession(ctx, tx, r, u.ID); e != nil {
		return e
	}
	if !auth.Verify(d.Password, hash) {
		return bad(401, "Current password is incorrect.")
	}
	var enabled bool
	if e = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM user_mfa WHERE user_id=$1 AND enabled)", u.ID).Scan(&enabled); e != nil {
		return e
	}
	if enabled && !u.MFA {
		return bad(403, "Confirm your authenticator in account security before changing your password.")
	}
	if _, e = tx.Exec(ctx, "UPDATE users SET password_hash=$2,password_change_required=false WHERE id=$1", u.ID, auth.Hash(d.NewPassword)); e != nil {
		return e
	}
	if _, e = tx.Exec(ctx, "DELETE FROM sessions WHERE user_id=$1", u.ID); e != nil {
		return e
	}
	if _, e = tx.Exec(ctx, "DELETE FROM verification_tokens WHERE user_id=$1 AND purpose='reset'", u.ID); e != nil {
		return e
	}
	if _, e = tx.Exec(ctx, "INSERT INTO audit_logs(actor,action,resource_id,reason)VALUES($1,'account.password-changed',$1,'Current password confirmed; sessions and reset links revoked')", u.ID); e != nil {
		return e
	}
	if e = s.notify(ctx, tx, u.ID, "security update"); e != nil {
		return e
	}
	if e = tx.Commit(ctx); e != nil {
		return e
	}
	s.clearCookie(w)
	s.message(w, "Password updated. All devices have been signed out. Sign in with your new password.")
	return nil
}

// Call with the user row locked, after waiting for any credential change.
func activeSession(ctx context.Context, tx pgx.Tx, r *http.Request, userID string) error {
	cookie, e := r.Cookie("reachaid_session")
	if e != nil {
		return bad(401, "Please sign in again.")
	}
	var active bool
	if e = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM sessions WHERE id=$1 AND user_id=$2 AND expires_at>now())", digest(cookie.Value), userID).Scan(&active); e != nil {
		return e
	}
	if !active {
		return bad(401, "Your session has expired. Please sign in again.")
	}
	return nil
}
