package platform

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestPreparePilot(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("Set isolated TEST_DATABASE_URL")
	}
	if !strings.Contains(databaseURL, "reachaid_test") {
		t.Fatal("isolated test database required")
	}
	ctx := context.Background()
	db, e := pgxpool.New(ctx, databaseURL)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	var exists bool
	if e = db.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM pg_roles WHERE rolname='reachaid_app')").Scan(&exists); e != nil {
		t.Fatal(e)
	}
	if exists {
		t.Skip("Provisioning test needs an isolated cluster without a pre-existing runtime role")
	}
	defer func() { _, _ = db.Exec(ctx, "DROP OWNED BY reachaid_app;DROP ROLE IF EXISTS reachaid_app") }()
	if _, e = db.Exec(ctx, "DROP SCHEMA public CASCADE;CREATE SCHEMA public"); e != nil {
		t.Fatal(e)
	}
	password := "Isolated permanent operator passphrase"
	runtimePassword := "Isolated quoted runtime password ' for test"
	if e = PreparePilot(ctx, db, "development", "operator@example.test", password, runtimePassword, false); e == nil {
		t.Fatal("development preparation accepted")
	}
	if e = PreparePilot(ctx, db, "production", "operator@example.test", password, "short", false); e == nil {
		t.Fatal("short runtime password accepted")
	}
	if e = PreparePilot(ctx, db, "production", "operator@example.test", password, runtimePassword, false); e != nil {
		t.Fatal("initial preparation", e)
	}
	if e = PreparePilot(ctx, db, "production", "operator@example.test", "Ignored replacement operator passphrase", runtimePassword, false); e != nil {
		t.Fatal("idempotent preparation", e)
	}
	config := db.Config()
	config.ConnConfig.User = "reachaid_app"
	config.ConnConfig.Password = runtimePassword
	runtime, e := pgxpool.NewWithConfig(ctx, config)
	if e != nil {
		t.Fatal(e)
	}
	defer runtime.Close()
	if e = ValidateDatabase(ctx, runtime, Config{Env: "production"}); e != nil {
		t.Fatal("runtime readiness", e)
	}
	var users int
	if e = runtime.QueryRow(ctx, "SELECT count(*) FROM users").Scan(&users); e != nil || users != 1 {
		t.Fatal("runtime data access", users, e)
	}
	for _, sql := range []string{"UPDATE audit_logs SET reason='forbidden'", "INSERT INTO schema_migrations(version)VALUES('forbidden')", "UPDATE deployment_environment SET name='test'", "INSERT INTO backup_runs(status)VALUES('succeeded')", "CREATE TABLE forbidden(id int)"} {
		if _, e = runtime.Exec(ctx, sql); e == nil {
			t.Fatal("runtime privilege escaped", sql)
		}
	}
	if e = BindEnvironment(ctx, db, "staging"); e == nil {
		t.Fatal("cross-environment binding accepted")
	}
	if e = PreparePilot(ctx, db, "production", "operator@example.test", password, strings.Repeat("x", 40), false); e == nil {
		t.Fatal("incorrect existing runtime password accepted")
	}
	if _, e = db.Exec(ctx, "INSERT INTO organizations(name,description,is_demo)VALUES('Fixture','Explicit test fixture',true)"); e != nil {
		t.Fatal(e)
	}
	if e = PreparePilot(ctx, db, "production", "operator@example.test", password, runtimePassword, false); e == nil {
		t.Fatal("demo contamination accepted")
	}
	// An unrelated public schema must survive a refused preparation untouched.
	if _, e = db.Exec(ctx, "DROP SCHEMA public CASCADE;CREATE SCHEMA public;CREATE TABLE legacy_record(id int)"); e != nil {
		t.Fatal(e)
	}
	if e = PreparePilot(ctx, db, "production", "operator@example.test", password, runtimePassword, false); e == nil {
		t.Fatal("unrelated schema adopted")
	}
	if e = db.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM pg_tables WHERE schemaname='public' AND tablename='legacy_record')").Scan(&exists); e != nil || !exists {
		t.Fatal("unrelated data removed")
	}
}
