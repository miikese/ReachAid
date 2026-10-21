package platform

import (
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"reachaid/api/internal/auth"
)

func (s *Server) mfaKey() []byte {
	key, e := base64.StdEncoding.DecodeString(s.Config.MFAKey)
	if e == nil && len(key) == 32 {
		return key
	}
	fallback := sha256.Sum256([]byte(s.Config.RateSecret))
	return fallback[:]
}
func privilegedRole(role string) bool {
	return role == "super_admin" || role == "admin" || role == "verification_officer" || role == "moderator"
}
func (s *Server) privileged(r *http.Request, u User) error {
	var enabled bool
	if e := s.DB.QueryRow(r.Context(), "SELECT EXISTS(SELECT 1 FROM user_mfa WHERE user_id=$1 AND enabled)", u.ID).Scan(&enabled); e != nil {
		return e
	}
	if !u.Verified {
		return bad(403, "Verify your email before accessing operations.")
	}
	if (s.Config.Live() || enabled) && !u.MFA {
		return bad(403, "Complete multi-factor authentication in account security before accessing operations.")
	}
	if time.Since(u.Reauth) > 15*time.Minute {
		return bad(403, "Confirm your password again in account security before accessing operations.")
	}
	return nil
}
func (s *Server) accountSecurity(w http.ResponseWriter, r *http.Request, path string) (bool, error) {
	if path != "auth/security" && path != "auth/password/change" && path != "auth/password/keep" && path != "auth/reauthenticate" && path != "auth/logout-all" && path != "auth/email/resend" && !strings.HasPrefix(path, "auth/mfa/") {
		return false, nil
	}
	u, e := s.authorize(r)
	if e != nil {
		return true, e
	}
	ctx := r.Context()
	if path == "auth/security" && r.Method == "GET" {
		var enabled bool
		var sessions int
		if e = s.DB.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM user_mfa WHERE user_id=$1 AND enabled),(SELECT count(*) FROM sessions WHERE user_id=$1 AND expires_at>now())", u.ID).Scan(&enabled, &sessions); e != nil {
			return true, e
		}
		var mailStatus string
		if e = s.DB.QueryRow(ctx, "SELECT coalesce((SELECT status FROM mail_outbox WHERE user_id=$1 AND kind='email' ORDER BY created_at DESC LIMIT 1),'none')", u.ID).Scan(&mailStatus); e != nil {
			return true, e
		}
		respond(w, 200, map[string]any{"last_email_status": mailStatus, "mfa_enabled": enabled, "mfa_authenticated": u.MFA, "mfa_required": s.Config.Live() && privilegedRole(u.Role), "active_sessions": sessions, "reauthentication_due": time.Since(u.Reauth) > 15*time.Minute, "password_change_required": false, "password_change_recommended": u.PasswordChangeRecommended, "is_operator": privilegedRole(u.Role)})
		return true, nil
	}
	if r.Method != "POST" {
		return true, bad(405, "Use POST for this operation.")
	}
	if e = s.limit(r, "security-"+u.ID, 10, 15*time.Minute); e != nil {
		return true, e
	}
	if path == "auth/password/keep" {
		var d struct{}
		if e = readJSON(w, r, &d); e != nil {
			return true, e
		}
		tx, e := s.DB.Begin(ctx)
		if e != nil {
			return true, e
		}
		defer tx.Rollback(ctx)
		result, e := tx.Exec(ctx, "UPDATE users SET password_change_required=false WHERE id=$1 AND password_change_required", u.ID)
		if e != nil {
			return true, e
		}
		if result.RowsAffected() > 0 {
			if _, e = tx.Exec(ctx, "INSERT INTO audit_logs(actor,action,resource_id,reason)VALUES($1,'account.password-kept',$1,'Account holder dismissed optional initial password recommendation; credential unchanged')", u.ID); e != nil {
				return true, e
			}
		}
		if e = tx.Commit(ctx); e != nil {
			return true, e
		}
		s.message(w, "Your current password is unchanged. You can change it whenever you choose.")
		return true, nil
	}
	if path == "auth/password/change" {
		return true, s.changePassword(w, r, u)
	}
	if path == "auth/email/resend" {
		if u.Verified {
			s.message(w, "Your email is already confirmed.")
			return true, nil
		}
		if e = s.limit(r, "resend-"+u.ID, 3, time.Hour); e != nil {
			return true, e
		}
		if e = s.mailToken(r, u.ID, "email"); e != nil {
			return true, e
		}
		s.message(w, "A new confirmation link has been prepared.")
		return true, nil
	}
	var d struct{ Password, Code string }
	if e = readJSON(w, r, &d); e != nil {
		return true, e
	}
	tx, e := s.DB.Begin(ctx)
	if e != nil {
		return true, e
	}
	defer tx.Rollback(ctx)
	// Serialize authentication elevation with password changes. Check the
	// session again after acquiring the account lock, so a revoked request
	// cannot recreate a session using an old password or second factor.
	var hash string
	if e = tx.QueryRow(ctx, "SELECT password_hash FROM users WHERE id=$1 FOR UPDATE", u.ID).Scan(&hash); e != nil {
		return true, e
	}
	if e = activeSession(ctx, tx, r, u.ID); e != nil {
		return true, e
	}
	if path != "auth/mfa/verify" && path != "auth/mfa/enable" {
		if len(d.Password) > 128 || !auth.Verify(d.Password, hash) {
			return true, bad(401, "Password is incorrect.")
		}
	}
	if path == "auth/logout-all" {
		if _, e = tx.Exec(ctx, "DELETE FROM sessions WHERE user_id=$1", u.ID); e != nil {
			return true, e
		}
		if _, e = tx.Exec(ctx, "INSERT INTO audit_logs(actor,action,resource_id,reason)VALUES($1,'account.logout-all',$1,'Password confirmed; all sessions revoked')", u.ID); e != nil {
			return true, e
		}
		if e = s.notify(ctx, tx, u.ID, "security update"); e != nil {
			return true, e
		}
		if e = tx.Commit(ctx); e != nil {
			return true, e
		}
		s.clearCookie(w)
		s.message(w, "All devices have been signed out.")
		return true, nil
	}
	if path == "auth/mfa/setup" {
		secret := auth.MFASecret()
		encrypted, e := auth.Seal(s.mfaKey(), secret)
		if e != nil {
			return true, e
		}
		result, e := tx.Exec(ctx, "INSERT INTO user_mfa(user_id,secret_ciphertext)VALUES($1,$2) ON CONFLICT(user_id)DO UPDATE SET secret_ciphertext=excluded.secret_ciphertext,last_step=-1,created_at=now() WHERE NOT user_mfa.enabled", u.ID, encrypted)
		if e != nil {
			return true, e
		}
		if result.RowsAffected() == 0 {
			return true, bad(409, "Multi-factor authentication is already enabled.")
		}
		cookie, _ := r.Cookie("reachaid_session")
		if _, e = tx.Exec(ctx, "UPDATE sessions SET reauthenticated_at=now() WHERE id=$1", digest(cookie.Value)); e != nil {
			return true, e
		}
		if e = tx.Commit(ctx); e != nil {
			return true, e
		}
		uri := "otpauth://totp/" + url.PathEscape("ReachAid:"+u.Email) + "?secret=" + secret + "&issuer=ReachAid&algorithm=SHA1&digits=6&period=30"
		respond(w, 200, map[string]string{"secret": secret, "uri": uri, "message": "Add this secret to your authenticator, then confirm a code. Keep the secret private."})
		return true, nil
	}
	var encrypted string
	var enabled bool
	var last int64
	var created time.Time
	e = tx.QueryRow(ctx, "SELECT secret_ciphertext,enabled,last_step,created_at FROM user_mfa WHERE user_id=$1 FOR UPDATE", u.ID).Scan(&encrypted, &enabled, &last, &created)
	if e != nil && e != pgx.ErrNoRows {
		return true, e
	}
	needsCode := path == "auth/mfa/verify" || path == "auth/mfa/enable" || enabled
	if needsCode {
		if e == pgx.ErrNoRows || (path == "auth/mfa/enable" && (enabled || time.Since(created) > 10*time.Minute)) || (path != "auth/mfa/enable" && !enabled) {
			return true, bad(409, "Set up multi-factor authentication first, or restart expired enrollment.")
		}
		secret, e := auth.Open(s.mfaKey(), encrypted)
		if e != nil {
			return true, bad(503, "Multi-factor authentication is temporarily unavailable.")
		}
		step, valid := auth.VerifyTOTP(secret, d.Code, time.Now(), last)
		if !valid && enabled && len(d.Code) == 16 {
			result, e := tx.Exec(ctx, "DELETE FROM mfa_recovery_codes WHERE user_id=$1 AND code_hash=$2", u.ID, digest(d.Code))
			if e != nil {
				return true, e
			}
			valid = result.RowsAffected() == 1
			step = last
		}
		if !valid {
			return true, bad(401, "The authentication code is invalid, expired or already used.")
		}
		if _, e = tx.Exec(ctx, "UPDATE user_mfa SET enabled=true,last_step=$2 WHERE user_id=$1", u.ID, step); e != nil {
			return true, e
		}
	}
	if path != "auth/reauthenticate" && path != "auth/mfa/verify" && path != "auth/mfa/enable" {
		return true, bad(404, "Unknown security operation.")
	}
	recovery := []string{}
	if path == "auth/mfa/enable" {
		for i := 0; i < 8; i++ {
			code := auth.Token()[:16]
			if _, e = tx.Exec(ctx, "INSERT INTO mfa_recovery_codes(user_id,code_hash)VALUES($1,$2)", u.ID, digest(code)); e != nil {
				return true, e
			}
			recovery = append(recovery, code)
		}
	}
	// Rotate both session identifier and CSRF after authentication elevation.
	old, _ := r.Cookie("reachaid_session")
	token, csrf := auth.Token(), auth.Token()
	if _, e = tx.Exec(ctx, "DELETE FROM sessions WHERE id=$1", digest(old.Value)); e != nil {
		return true, e
	}
	reauth := u.Reauth
	if path == "auth/reauthenticate" {
		reauth = time.Now()
	}
	if _, e = tx.Exec(ctx, "INSERT INTO sessions(id,user_id,csrf,expires_at,mfa_authenticated,reauthenticated_at,created_at)VALUES($1,$2,$3,$4,$5,$6,$7)", digest(token), u.ID, csrf, u.SessionExpires, needsCode, reauth, u.SessionCreated); e != nil {
		return true, e
	}
	if _, e = tx.Exec(ctx, "INSERT INTO audit_logs(actor,action,resource_id,reason)VALUES($1,'account.reauthenticated',$1,'Credential confirmation and session rotation')", u.ID); e != nil {
		return true, e
	}
	if path == "auth/mfa/enable" {
		if e = s.notify(ctx, tx, u.ID, "security update"); e != nil {
			return true, e
		}
	}
	if e = tx.Commit(ctx); e != nil {
		return true, e
	}
	http.SetCookie(w, &http.Cookie{Name: "reachaid_session", Value: token, Path: "/", HttpOnly: true, Secure: strings.HasPrefix(s.Config.Origin, "https://"), SameSite: http.SameSiteLaxMode, MaxAge: 43200})
	respond(w, 200, map[string]any{"message": "Authentication confirmed. Your session has been rotated.", "recovery_codes": recovery})
	return true, nil
}
func (s *Server) clearCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: "reachaid_session", Path: "/", HttpOnly: true, Secure: strings.HasPrefix(s.Config.Origin, "https://"), SameSite: http.SameSiteLaxMode, MaxAge: -1})
}
