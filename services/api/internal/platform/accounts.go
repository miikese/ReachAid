package platform

import (
	"encoding/json"
	"github.com/jackc/pgx/v5"
	"net/http"
	"reachaid/api/internal/auth"
	"reachaid/api/internal/directory"
	"strings"
	"time"
)

func (s *Server) message(w http.ResponseWriter, message string) {
	respond(w, 200, map[string]string{"message": message})
}
func (s *Server) mailToken(r *http.Request, id, purpose string) error {
	if s.Config.Env == "production" {
		return bad(503, "Email delivery is not configured. Contact the platform operator.")
	}
	token := auth.Token()
	tx, e := s.DB.Begin(r.Context())
	if e != nil {
		return e
	}
	defer tx.Rollback(r.Context())
	_, e = tx.Exec(r.Context(), "DELETE FROM verification_tokens WHERE user_id=$1 AND purpose=$2", id, purpose)
	if e != nil {
		return e
	}
	_, e = tx.Exec(r.Context(), "INSERT INTO verification_tokens(id,user_id,purpose,expires_at)VALUES($1,$2,$3,$4)", digest(token), id, purpose, time.Now().Add(time.Hour))
	if e != nil {
		return e
	}
	page := "/verify-email/?token="
	if purpose == "reset" {
		page = "/reset-password/?token="
	}
	payload, _ := json.Marshal(map[string]string{"url": s.Config.Origin + page + token, "delivery": "operator-only local capture; not sent"})
	_, e = tx.Exec(r.Context(), "INSERT INTO mail_outbox(user_id,kind,payload)VALUES($1,$2,$3)", id, purpose, payload)
	if e != nil {
		return e
	}
	return tx.Commit(r.Context())
}
func (s *Server) accounts(w http.ResponseWriter, r *http.Request, path string) error {
	ctx := r.Context()
	if path == "auth/me" && r.Method == "GET" {
		u, e := s.user(r)
		if e != nil {
			respond(w, 200, map[string]any{"user": nil})
			return nil
		}
		respond(w, 200, map[string]any{"user": u})
		return nil
	}
	if path == "auth/register" && r.Method == "POST" {
		if e := s.limit(r, "register", 4, time.Hour); e != nil {
			return e
		}
		var d struct {
			Email, Name, Password string
			Consent               bool
		}
		if e := readJSON(w, r, &d); e != nil {
			return e
		}
		em, valid := email(d.Email)
		if !valid || directory.Required(d.Name, 2, 80) != nil || len(d.Password) < 12 || len(d.Password) > 128 || !d.Consent {
			return bad(400, "Enter a valid name and email, a password of 12–128 characters, and accept the privacy notice.")
		}
		var id string
		e := s.DB.QueryRow(ctx, "INSERT INTO users(email,name,password_hash)VALUES($1,$2,$3) ON CONFLICT(email) DO NOTHING RETURNING id::text", em, strings.TrimSpace(d.Name), auth.Hash(d.Password)).Scan(&id)
		if e == pgx.ErrNoRows {
			return bad(400, "An account could not be created with these details. Try signing in or resetting your password.")
		}
		if e != nil {
			return e
		}
		if e = s.session(w, r, id); e != nil {
			return e
		}
		if s.Config.Env != "production" {
			if e = s.mailToken(r, id, "email"); e != nil {
				return e
			}
		}
		respond(w, 201, map[string]string{"message": "Account created. Email delivery is not enabled; a development verification link is captured for the operator."})
		return nil
	}
	if path == "auth/login" && r.Method == "POST" {
		if e := s.limit(r, "login", 8, 15*time.Minute); e != nil {
			return e
		}
		var d struct{ Email, Password string }
		if e := readJSON(w, r, &d); e != nil {
			return e
		}
		em, _ := email(d.Email)
		var id, hash string
		var suspended bool
		e := s.DB.QueryRow(ctx, "SELECT id::text,password_hash,suspended FROM users WHERE email=$1", em).Scan(&id, &hash, &suspended)
		if e != nil {
			hash = s.dummyHash
		}
		if len(d.Password) > 128 || !auth.Verify(d.Password, hash) || id == "" || suspended {
			return bad(401, "Email or password is incorrect.")
		}
		if e = s.session(w, r, id); e != nil {
			return e
		}
		s.message(w, "Signed in.")
		return nil
	}
	if path == "auth/password/forgot" && r.Method == "POST" {
		if e := s.limit(r, "forgot", 3, time.Hour); e != nil {
			return e
		}
		var d struct{ Email string }
		if e := readJSON(w, r, &d); e != nil {
			return e
		}
		em, _ := email(d.Email)
		var id string
		e := s.DB.QueryRow(ctx, "SELECT id::text FROM users WHERE email=$1", em).Scan(&id)
		if e == nil && s.Config.Env != "production" {
			if e = s.mailToken(r, id, "reset"); e != nil {
				return e
			}
		}
		s.message(w, "If an eligible account exists, recovery instructions will be prepared. Email delivery is not enabled in this development release.")
		return nil
	}
	if (path == "auth/password/reset" || path == "auth/email/verify") && r.Method == "POST" {
		if e := s.limit(r, "tokens", 10, time.Hour); e != nil {
			return e
		}
		var d struct{ Token, Password string }
		if e := readJSON(w, r, &d); e != nil {
			return e
		}
		if len(d.Token) != 43 {
			return bad(400, "This link is invalid or has expired.")
		}
		purpose := "email"
		if path == "auth/password/reset" {
			purpose = "reset"
			if len(d.Password) < 12 || len(d.Password) > 128 {
				return bad(400, "Use a password of 12–128 characters.")
			}
		}
		tx, e := s.DB.Begin(ctx)
		if e != nil {
			return e
		}
		defer tx.Rollback(ctx)
		var id string
		e = tx.QueryRow(ctx, "DELETE FROM verification_tokens WHERE id=$1 AND purpose=$2 AND expires_at>now() RETURNING user_id::text", digest(d.Token), purpose).Scan(&id)
		if e != nil {
			return bad(400, "This link is invalid or has expired.")
		}
		if purpose == "email" {
			_, e = tx.Exec(ctx, "UPDATE users SET email_verified=true WHERE id=$1", id)
		} else {
			_, e = tx.Exec(ctx, "UPDATE users SET password_hash=$2 WHERE id=$1", id, auth.Hash(d.Password))
			if e == nil {
				_, e = tx.Exec(ctx, "DELETE FROM sessions WHERE user_id=$1", id)
			}
		}
		if e != nil {
			return e
		}
		if e = tx.Commit(ctx); e != nil {
			return e
		}
		s.message(w, "Your account has been updated. You can sign in.")
		return nil
	}
	u, e := s.authorize(r)
	if e != nil {
		return e
	}
	if path == "auth/logout" && r.Method == "POST" {
		c, _ := r.Cookie("reachaid_session")
		if _, e = s.DB.Exec(ctx, "DELETE FROM sessions WHERE id=$1", digest(c.Value)); e != nil {
			return e
		}
		http.SetCookie(w, &http.Cookie{Name: "reachaid_session", Path: "/", HttpOnly: true, Secure: strings.HasPrefix(s.Config.Origin, "https://"), SameSite: http.SameSiteLaxMode, MaxAge: -1})
		s.message(w, "Signed out.")
		return nil
	}
	if path == "users/me" && r.Method == "GET" {
		respond(w, 200, u)
		return nil
	}
	if path == "users/me" && r.Method == "PATCH" {
		var d struct{ Name string }
		if e = readJSON(w, r, &d); e != nil {
			return e
		}
		if directory.Required(d.Name, 2, 80) != nil {
			return bad(400, "Use a name of 2–80 characters.")
		}
		_, e = s.DB.Exec(ctx, "UPDATE users SET name=$2 WHERE id=$1", u.ID, strings.TrimSpace(d.Name))
		if e != nil {
			return e
		}
		s.message(w, "Name updated.")
		return nil
	}
	if path == "users/me/export" && r.Method == "GET" {
		saved, e := s.saved(r, u.ID)
		if e != nil {
			return e
		}
		rows, e := s.DB.Query(ctx, "SELECT jsonb_build_object('id',id,'category',category,'description',description,'status',status,'created_at',created_at) FROM listing_reports WHERE user_id=$1", u.ID)
		if e != nil {
			return e
		}
		reports := []json.RawMessage{}
		defer rows.Close()
		for rows.Next() {
			var raw []byte
			if e = rows.Scan(&raw); e != nil {
				return e
			}
			reports = append(reports, raw)
		}
		w.Header().Set("Content-Disposition", "attachment; filename=reachaid-account.json")
		u.CSRF = ""
		respond(w, 200, map[string]any{"account": u, "saved_services": saved, "reports": reports})
		return rows.Err()
	}
	if path == "users/me" && r.Method == "DELETE" {
		var d struct{ Password, Confirmation string }
		if e = readJSON(w, r, &d); e != nil {
			return e
		}
		var hash string
		if e = s.DB.QueryRow(ctx, "SELECT password_hash FROM users WHERE id=$1", u.ID).Scan(&hash); e != nil {
			return e
		}
		if d.Confirmation != "DELETE" || !auth.Verify(d.Password, hash) {
			return bad(400, "Confirm your password and type DELETE.")
		}
		var owns bool
		if e = s.DB.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM organization_memberships WHERE user_id=$1 AND role='owner')", u.ID).Scan(&owns); e != nil {
			return e
		}
		if owns {
			return bad(409, "Transfer organisation ownership with the operator before deleting this account.")
		}
		_, e = s.DB.Exec(ctx, "DELETE FROM users WHERE id=$1", u.ID)
		if e != nil {
			return e
		}
		http.SetCookie(w, &http.Cookie{Name: "reachaid_session", Path: "/", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteLaxMode})
		s.message(w, "Your account and saved services have been deleted. Moderation history is retained without your account contact details.")
		return nil
	}
	if path == "users/me/listing-reports" && r.Method == "GET" {
		rows, e := s.DB.Query(ctx, "SELECT jsonb_build_object('id',id,'service_id',service_id,'category',category,'description',description,'status',status,'resolution',resolution,'created_at',created_at) FROM listing_reports WHERE user_id=$1 ORDER BY created_at DESC LIMIT 100", u.ID)
		if e != nil {
			return e
		}
		return rawRows(w, rows, "items")
	}
	if path == "users/me/saved-services" && r.Method == "GET" {
		items, e := s.saved(r, u.ID)
		if e != nil {
			return e
		}
		respond(w, 200, map[string]any{"items": items})
		return nil
	}
	if path == "users/me/saved-services" && r.Method == "POST" {
		var d struct {
			ServiceID string `json:"service_id"`
		}
		if e = readJSON(w, r, &d); e != nil {
			return e
		}
		if !UUID(d.ServiceID) {
			return bad(400, "Choose a valid service.")
		}
		_, e = s.getService(r, d.ServiceID, false)
		if e != nil {
			return e
		}
		_, e = s.DB.Exec(ctx, "INSERT INTO saved_services(user_id,service_id)VALUES($1,$2) ON CONFLICT DO NOTHING", u.ID, d.ServiceID)
		if e != nil {
			return e
		}
		s.message(w, "Service saved.")
		return nil
	}
	if strings.HasPrefix(path, "users/me/saved-services/") && r.Method == "DELETE" {
		id := strings.TrimPrefix(path, "users/me/saved-services/")
		if !UUID(id) {
			return bad(404, "Service not found.")
		}
		_, e = s.DB.Exec(ctx, "DELETE FROM saved_services WHERE user_id=$1 AND service_id=$2", u.ID, id)
		if e != nil {
			return e
		}
		s.message(w, "Service removed.")
		return nil
	}
	return bad(404, "This account operation was not found.")
}
func (s *Server) saved(r *http.Request, id string) ([]directory.Service, error) {
	return s.readServices(r, publicSelect+" WHERE "+s.publicWhere()+" AND s.id IN(SELECT service_id FROM saved_services WHERE user_id=$2) ORDER BY s.name", s.Config.Demo, id)
}
