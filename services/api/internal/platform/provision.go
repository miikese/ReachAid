package platform

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"reachaid/api/migrations"
)

// BindEnvironment is deliberately separate from runtime startup. A first live
// binding must precede operator creation and cannot adopt development records.
func BindEnvironment(ctx context.Context, db *pgxpool.Pool, env string) error {
	if env != "development" && env != "test" && env != "staging" && env != "production" {
		return fmt.Errorf("invalid deployment environment")
	}
	if e := migrations.Check(ctx, db); e != nil {
		return e
	}
	tx, e := db.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	if _, e = tx.Exec(ctx, "SELECT pg_advisory_xact_lock(17290344)"); e != nil {
		return e
	}
	var existing string
	e = tx.QueryRow(ctx, "SELECT name FROM deployment_environment WHERE singleton").Scan(&existing)
	if e != nil && e != pgx.ErrNoRows {
		return e
	}
	if existing != "" && existing != env {
		return fmt.Errorf("database is bound to another environment")
	}
	if env == "staging" || env == "production" {
		var populated, demo bool
		if e = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM users) OR EXISTS(SELECT 1 FROM services) OR EXISTS(SELECT 1 FROM organizations), EXISTS(SELECT 1 FROM services WHERE is_demo) OR EXISTS(SELECT 1 FROM organizations WHERE is_demo)").Scan(&populated, &demo); e != nil {
			return e
		}
		if demo || (existing == "" && populated) {
			return fmt.Errorf("live binding requires a new empty database without demo fixtures")
		}
	}
	if _, e = tx.Exec(ctx, "INSERT INTO deployment_environment(name)VALUES($1)ON CONFLICT(singleton)DO NOTHING", env); e != nil {
		return e
	}
	if _, e = tx.Exec(ctx, "INSERT INTO audit_logs(action,reason)VALUES('deployment.bound',$1)", "Explicit operator environment binding: "+env); e != nil {
		return e
	}
	return tx.Commit(ctx)
}

// PreparePilot runs only in a one-off operator job with the migration-owner
// connection. The web service receives only the separate runtime credential.
func PreparePilot(ctx context.Context, db *pgxpool.Pool, env, address, password, runtimePassword string, temporary bool) error {
	if env != "staging" && env != "production" {
		return fmt.Errorf("pilot preparation requires a live environment")
	}
	if _, valid := email(address); !valid || len(password) > 128 || (temporary && len(password) < 8) || (!temporary && len(password) < 16) {
		return fmt.Errorf("configure valid private operator credentials")
	}
	if len(runtimePassword) < 32 || len(runtimePassword) > 128 {
		return fmt.Errorf("runtime password must contain 32–128 random characters")
	}
	// Refuse to migrate an existing unrelated or development schema.
	var tables int
	if e := db.QueryRow(ctx, "SELECT count(*) FROM pg_tables WHERE schemaname='public' AND tablename NOT IN('spatial_ref_sys')").Scan(&tables); e != nil {
		return e
	}
	if tables > 0 {
		var bound string
		if e := db.QueryRow(ctx, "SELECT name FROM deployment_environment WHERE singleton").Scan(&bound); e != nil || bound != env {
			return fmt.Errorf("pilot preparation refuses an unbound or differently bound populated database")
		}
	}
	if e := migrations.Apply(ctx, db); e != nil {
		return e
	}
	if e := BindEnvironment(ctx, db, env); e != nil {
		return e
	}
	if _, e := BootstrapOperator(ctx, db, address, password, temporary); e != nil {
		return e
	}
	if e := provisionRuntime(ctx, db, runtimePassword); e != nil {
		return e
	}
	// Test the actual runtime login instead of assuming a repeated setup's
	// supplied secret matches the role's existing password.
	config := db.Config().ConnConfig.Copy()
	config.User = "reachaid_app"
	config.Password = runtimePassword
	runtime, e := pgx.ConnectConfig(ctx, config)
	if e != nil {
		return fmt.Errorf("runtime credential verification failed")
	}
	defer runtime.Close(ctx)
	return runtime.Ping(ctx)
}

func provisionRuntime(ctx context.Context, db *pgxpool.Pool, password string) error {
	tx, e := db.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	if _, e = tx.Exec(ctx, "SELECT pg_advisory_xact_lock(17290346)"); e != nil {
		return e
	}
	var exists, unsafe bool
	if e = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pg_roles WHERE rolname='reachaid_app'),
		EXISTS(SELECT 1 FROM pg_roles r WHERE r.rolname='reachaid_app' AND (r.rolsuper OR r.rolcreatedb OR r.rolcreaterole OR r.rolreplication OR EXISTS(SELECT 1 FROM pg_auth_members m WHERE m.member=r.oid)))
		OR EXISTS(SELECT 1 FROM pg_tables WHERE schemaname='public' AND tableowner='reachaid_app')`).Scan(&exists, &unsafe); e != nil {
		return e
	}
	if unsafe {
		return fmt.Errorf("existing runtime role has unsafe privileges or owns application tables")
	}
	if !exists {
		var sql string
		if e = tx.QueryRow(ctx, "SELECT format('CREATE ROLE reachaid_app LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOINHERIT PASSWORD %L',$1::text)", password).Scan(&sql); e != nil {
			return e
		}
		if _, e = tx.Exec(ctx, sql); e != nil {
			return e
		}
	}
	var database string
	if e = tx.QueryRow(ctx, "SELECT current_database()").Scan(&database); e != nil {
		return e
	}
	if _, e = tx.Exec(ctx, "GRANT CONNECT ON DATABASE "+pgx.Identifier{database}.Sanitize()+" TO reachaid_app"); e != nil {
		return e
	}
	_, e = tx.Exec(ctx, `GRANT USAGE ON SCHEMA public TO reachaid_app;
		GRANT SELECT,INSERT,UPDATE,DELETE ON ALL TABLES IN SCHEMA public TO reachaid_app;
		REVOKE UPDATE,DELETE,TRUNCATE ON audit_logs FROM reachaid_app;
		REVOKE UPDATE,DELETE,TRUNCATE ON complaint_history,staff_request_decisions FROM reachaid_app;
		REVOKE ALL ON schema_migrations,deployment_environment,backup_runs FROM reachaid_app;
		GRANT SELECT ON schema_migrations,deployment_environment,backup_runs TO reachaid_app;
		REVOKE CREATE ON SCHEMA public FROM PUBLIC;`)
	if e != nil {
		return e
	}
	return tx.Commit(ctx)
}
