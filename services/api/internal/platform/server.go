package platform

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"log/slog"
	"net/http"
	"net/mail"
	"os"
	"path/filepath"
	"reachaid/api/internal/auth"
	"reachaid/api/internal/buildinfo"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Config struct {
	Origin, Env, StaticDir, RateSecret         string
	Demo                                       bool
	FreshnessDays                              int
	MailProvider, MailFrom, MailAPIKey, MFAKey string
	TrustedProxyCIDRs                          []string
	ReleaseState                               string
	RegistrationOpen                           bool
}
type Server struct {
	DB               *pgxpool.Pool
	Config           Config
	dummyHash        string
	metricsMu        sync.Mutex
	metricsAt        time.Time
	requests, errors int
}
type User struct {
	ID                        string    `json:"id"`
	Email                     string    `json:"email"`
	Name                      string    `json:"name"`
	Role                      string    `json:"role"`
	Verified                  bool      `json:"email_verified"`
	CSRF                      string    `json:"csrf"`
	Reauth                    time.Time `json:"-"`
	MFA                       bool      `json:"mfa_authenticated"`
	Pilot                     bool      `json:"pilot_access"`
	PasswordChangeRequired    bool      `json:"password_change_required"`
	PasswordChangeRecommended bool      `json:"password_change_recommended"`
	SessionCreated            time.Time `json:"-"`
	SessionExpires            time.Time `json:"-"`
}
type apiError struct {
	Status  int
	Message string
}

func (e apiError) Error() string           { return e.Message }
func bad(status int, message string) error { return apiError{status, message} }
func digest(value string) string           { v := sha256.Sum256([]byte(value)); return hex.EncodeToString(v[:]) }
func New(db *pgxpool.Pool, c Config) *Server {
	if c.Live() && c.Demo {
		panic("DEMO_MODE cannot be enabled in production")
	}
	if c.MailProvider == "" {
		c.MailProvider = "capture"
	}
	return &Server{DB: db, Config: c, dummyHash: auth.Hash(auth.Token())}
}
func respond(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
func problem(w http.ResponseWriter, err error) {
	status := 500
	message := "The request could not be completed. Please try again."
	var a apiError
	if errors.As(err, &a) {
		status = a.Status
		message = a.Message
	} else {
		slog.Error("request failed", "type", fmt.Sprintf("%T", err))
	}
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]any{"type": "about:blank", "title": http.StatusText(status), "status": status, "detail": message})
}
func readJSON(w http.ResponseWriter, r *http.Request, to any) error {
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		return bad(415, "Send JSON.")
	}
	r.Body = http.MaxBytesReader(w, r.Body, 16384)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if e := d.Decode(to); e != nil {
		return bad(400, "The submitted fields are invalid or too large.")
	}
	var extra any
	if e := d.Decode(&extra); e != nil && e.Error() == "EOF" {
		return nil
	}
	return bad(400, "Send one JSON object.")
}
func UUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, c := range s {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			if c != '-' {
				return false
			}
		} else if !strings.ContainsRune("0123456789abcdefABCDEF", c) {
			return false
		}
	}
	return true
}
func (s *Server) limit(r *http.Request, kind string, max int, period time.Duration) error {
	return s.limitIdentity(r, s.clientIP(r), kind, max, period)
}
func (s *Server) limitIdentity(r *http.Request, identity, kind string, max int, period time.Duration) error {
	key := digest(s.Config.RateSecret + identity + kind + strconv.FormatInt(time.Now().Unix()/int64(period.Seconds()), 10))
	var n int
	e := s.DB.QueryRow(r.Context(), "INSERT INTO rate_limits(id,count,expires_at)VALUES($1,1,$2) ON CONFLICT(id) DO UPDATE SET count=rate_limits.count+1 RETURNING count", key, time.Now().Add(period)).Scan(&n)
	if e != nil {
		return e
	}
	if n > max {
		return bad(429, "Too many requests. Please try again later.")
	}
	return nil
}
func (s *Server) user(r *http.Request) (User, error) {
	var u User
	c, e := r.Cookie("reachaid_session")
	if e != nil {
		return u, bad(401, "Please sign in to continue.")
	}
	// The existing database flag now records an optional recommendation. Keep
	// password_change_required=false in the API for older clients.
	e = s.DB.QueryRow(r.Context(), "SELECT u.id::text,u.email,u.name,u.role,u.email_verified,s.csrf,s.reauthenticated_at,s.mfa_authenticated,s.created_at,s.expires_at,u.pilot_access,u.password_change_required FROM sessions s JOIN users u ON u.id=s.user_id WHERE s.id=$1 AND s.expires_at>now() AND NOT u.suspended", digest(c.Value)).Scan(&u.ID, &u.Email, &u.Name, &u.Role, &u.Verified, &u.CSRF, &u.Reauth, &u.MFA, &u.SessionCreated, &u.SessionExpires, &u.Pilot, &u.PasswordChangeRecommended)
	if e != nil {
		if errors.Is(e, pgx.ErrNoRows) {
			return u, bad(401, "Your session has expired. Please sign in again.")
		}
		return u, bad(503, "Account services are temporarily unavailable. Please retry in a moment.")
	}
	return u, nil
}
func (s *Server) authorize(r *http.Request, roles ...string) (User, error) {
	u, e := s.user(r)
	if e != nil {
		return u, e
	}
	if len(roles) > 0 {
		allowed := false
		for _, role := range roles {
			if u.Role == role {
				allowed = true
			}
		}
		if !allowed {
			return u, bad(403, "Your account does not have permission for this operation.")
		}
	}
	if r.Method != "GET" && r.Method != "HEAD" && r.Header.Get("X-CSRF-Token") != u.CSRF {
		return u, bad(403, "Refresh the page before submitting this request.")
	}
	return u, nil
}
func (s *Server) session(w http.ResponseWriter, r *http.Request, id string) error {
	token, csrf := auth.Token(), auth.Token()
	_, e := s.DB.Exec(r.Context(), "INSERT INTO sessions(id,user_id,csrf,expires_at)VALUES($1,$2,$3,$4)", digest(token), id, csrf, time.Now().Add(12*time.Hour))
	if e != nil {
		return e
	}
	if old, e := r.Cookie("reachaid_session"); e == nil {
		if _, e = s.DB.Exec(r.Context(), "DELETE FROM sessions WHERE id=$1", digest(old.Value)); e != nil {
			return e
		}
	}
	http.SetCookie(w, &http.Cookie{Name: "reachaid_session", Value: token, Path: "/", HttpOnly: true, Secure: strings.HasPrefix(s.Config.Origin, "https://"), SameSite: http.SameSiteLaxMode, MaxAge: 43200})
	return nil
}
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/", func(w http.ResponseWriter, r *http.Request) {
		if e := s.dispatch(w, r); e != nil {
			problem(w, e)
		}
	})
	mux.HandleFunc("/health/live", func(w http.ResponseWriter, r *http.Request) { respond(w, 200, map[string]string{"status": "ok"}) })
	mux.HandleFunc("/health/ready", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if s.DB.Ping(ctx) != nil {
			problem(w, bad(503, "Service is starting. Please retry."))
			return
		}
		respond(w, 200, map[string]string{"status": "ready"})
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if s.Config.StaticDir == "" {
			http.NotFound(w, r)
			return
		}
		path := filepath.Clean("/" + r.URL.Path)
		actual := filepath.Join(s.Config.StaticDir, path)
		if info, e := os.Stat(actual); e == nil && info.IsDir() {
			actual = filepath.Join(actual, "index.html")
		}
		if _, e := os.Stat(actual); e != nil {
			w.WriteHeader(404)
			http.ServeFile(w, r, filepath.Join(s.Config.StaticDir, "404.html"))
			return
		}
		if filepath.Ext(actual) == ".html" || path == "/release.json" || path == "/sw.js" {
			w.Header().Set("Cache-Control", "no-cache")
		}
		http.ServeFile(w, r, actual)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			recorder := &statusWriter{ResponseWriter: w, status: 200}
			w = recorder
			defer func() { s.recordRequest(recorder.status) }()
		}
		if s.Config.Env != "production" || s.Config.ReleaseState != "public" {
			w.Header().Set("X-Robots-Tag", "noindex, nofollow")
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		if strings.HasPrefix(r.URL.Path, "/verify-email") || strings.HasPrefix(r.URL.Path, "/reset-password") || strings.HasPrefix(r.URL.Path, "/provider") {
			w.Header().Set("Referrer-Policy", "no-referrer")
		}
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(self)")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data: https://tile.openstreetmap.org; connect-src 'self'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'")
		if strings.HasPrefix(s.Config.Origin, "https://") {
			w.Header().Set("Strict-Transport-Security", "max-age=31536000")
		}
		if strings.HasPrefix(r.URL.Path, "/api/") {
			w.Header().Set("Cache-Control", "no-store")
			if r.Method != "GET" && r.Method != "HEAD" {
				if r.Header.Get("Origin") != s.Config.Origin || r.Header.Get("X-ReachAid-Request") != "1" || r.Header.Get("Sec-Fetch-Site") == "cross-site" {
					problem(w, bad(403, "Cross-origin requests are not allowed."))
					return
				}
			}
			if e := s.limit(r, "api", 300, time.Minute); e != nil {
				problem(w, e)
				return
			}
		}
		mux.ServeHTTP(w, r)
	})
}
func (s *Server) dispatch(w http.ResponseWriter, r *http.Request) error {
	path := strings.TrimPrefix(r.URL.Path, "/api/v1/")
	if s.Config.Live() && s.Config.ReleaseState != "public" && (path == "organizations" || path == "services" || path == "search/services" || strings.HasPrefix(path, "services/") || path == "listing-reports" || strings.HasPrefix(path, "users/me/saved-services")) {
		u, e := s.user(r)
		if e != nil {
			return e
		}
		if !u.Verified || (!u.Pilot && !privilegedRole(u.Role)) {
			return bad(403, "This controlled pilot is limited to accounts approved by the operator.")
		}
	}

	if path == "config" && r.Method == "GET" {
		respond(w, 200, map[string]any{"demo_mode": s.Config.Demo, "release": s.Config.Env, "mail_delivery": s.Config.MailProvider, "registration_open": s.Config.RegistrationOpen || !s.Config.Live(), "release_state": s.Config.ReleaseState, "freshness_days": s.Config.FreshnessDays, "referrals_enabled": false})
		return nil
	}
	if path == "version" && r.Method == "GET" {
		respond(w, 200, map[string]string{"version": "0.2.0", "release": s.Config.Env, "git_sha": buildinfo.Release.GitSHA, "release_id": buildinfo.Release.ReleaseID})
		return nil
	}
	if strings.HasPrefix(path, "auth/") || strings.HasPrefix(path, "users/me") {
		return s.accounts(w, r, path)
	}
	if strings.HasPrefix(path, "admin/") {
		return s.admin(w, r, path)
	}
	if strings.HasPrefix(path, "provider/") {
		return s.provider(w, r, path)
	}
	if path == "listing-reports" && r.Method == "POST" {
		return s.report(w, r)
	}
	return s.directory(w, r, path)
}
func email(value string) (string, bool) {
	v := strings.ToLower(strings.TrimSpace(value))
	a, e := mail.ParseAddress(v)
	return v, e == nil && a.Address == v && len(v) <= 254
}

var _ = pgx.ErrNoRows
