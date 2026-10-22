package platform

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5/pgxpool"
	"net/http/httptest"
	"reachaid/api/internal/buildinfo"
	"testing"
)

func TestVersionReportsOnlyPublicBuildIdentity(t *testing.T) {
	t.Setenv("DATABASE_URL", "private-database-credential")
	t.Setenv("RAILWAY_GIT_COMMIT_SHA", "runtime-cannot-relabel-an-image")
	s := &Server{Config: Config{Env: "production", RateSecret: "private-rate-secret"}}
	w := httptest.NewRecorder()
	if err := s.dispatch(w, httptest.NewRequest("GET", "/api/v1/version", nil)); err != nil {
		t.Fatal(err)
	}
	var body map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if w.Code != 200 || len(body) != 4 || body["release"] != "production" || body["version"] != "0.2.0" || body["git_sha"] != buildinfo.Release.GitSHA || body["release_id"] != buildinfo.Release.ReleaseID {
		t.Fatalf("unexpected public release identity: %v", body)
	}
}

func TestAccountServiceOutageDoesNotBecomeAnExpiredSession(t *testing.T) {
	db, err := pgxpool.New(context.Background(), "postgres://isolated:unused@127.0.0.1:1/reachaid_test")
	if err != nil {
		t.Fatal(err)
	}
	db.Close()
	s := &Server{DB: db}
	for _, path := range []string{"auth/me", "auth/security"} {
		r := httptest.NewRequest("GET", "/api/v1/"+path, nil)
		r.Header.Set("Cookie", "reachaid_session=isolated-test-session")
		w := httptest.NewRecorder()
		err := s.accounts(w, r, path)
		var failure apiError
		if !errors.As(err, &failure) || failure.Status != 503 {
			t.Fatalf("%s: database outage was mistaken for missing authentication: %v", path, err)
		}
	}
}
