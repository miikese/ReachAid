package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"log"
	"os"
	"reachaid/api/internal/auth"
	"reachaid/api/internal/importer"
	"reachaid/api/internal/mailer"
	"reachaid/api/internal/platform"
	"reachaid/api/migrations"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Use: ops migrate|bind-environment|seed-demo|bootstrap|mail|send-mail|reminders|import-csv|reverse-import|cleanup")
	}
	ctx := context.Background()
	if os.Getenv("DATABASE_URL") == "" {
		log.Fatal("Set an explicit DATABASE_URL")
	}
	db, e := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if e != nil {
		log.Fatal("Database configuration failed")
	}
	defer db.Close()
	env := os.Getenv("APP_ENV")
	if env == "" {
		env = "development"
	}
	if env != "development" && env != "test" && env != "staging" && env != "production" {
		log.Fatal("Invalid APP_ENV")
	}
	if os.Args[1] != "migrate" && os.Args[1] != "bind-environment" {
		var bound string
		err := db.QueryRow(ctx, "SELECT name FROM deployment_environment WHERE singleton").Scan(&bound)
		if err == nil && bound != env {
			log.Fatal("Database is bound to a different environment")
		}
	}
	switch os.Args[1] {
	case "pilot-access":
		target := strings.ToLower(strings.TrimSpace(os.Getenv("PILOT_EMAIL")))
		access := os.Getenv("PILOT_ACCESS")
		if !strings.Contains(target, "@") || (access != "grant" && access != "revoke") {
			log.Fatal("Set PILOT_EMAIL and PILOT_ACCESS=grant or revoke privately")
		}
		tx, e := db.Begin(ctx)
		if e != nil {
			log.Fatal("Database unavailable")
		}
		defer tx.Rollback(ctx)
		var id string
		if e = tx.QueryRow(ctx, "UPDATE users SET pilot_access=$2 WHERE email=$1 AND email_verified AND NOT suspended RETURNING id::text", target, access == "grant").Scan(&id); e != nil {
			log.Fatal("Eligible verified account not found")
		}
		if _, e = tx.Exec(ctx, "INSERT INTO audit_logs(action,resource_id,reason)VALUES('pilot.access-changed',$1,$2)", id, "Explicit operator pilot access: "+access); e != nil {
			log.Fatal("Audit write failed")
		}
		if e = tx.Commit(ctx); e != nil {
			log.Fatal("Pilot access update failed")
		}
		fmt.Println("Pilot access updated")
	case "bind-environment":
		tx, e := db.Begin(ctx)
		if e != nil {
			log.Fatal("Database unavailable")
		}
		defer tx.Rollback(ctx)
		var bound bool
		if e = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM deployment_environment)").Scan(&bound); e != nil {
			log.Fatal("Run migrations before environment binding")
		}
		if !bound && (env == "staging" || env == "production") {
			var populated bool
			if e = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM users) OR EXISTS(SELECT 1 FROM services) OR EXISTS(SELECT 1 FROM organizations)").Scan(&populated); e != nil {
				log.Fatal("Database inspection failed")
			}
			if populated {
				log.Fatal("First live environment binding requires a new empty database; do not reuse development or preview data")
			}
		}
		var demo bool
		if e = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM services WHERE is_demo) OR EXISTS(SELECT 1 FROM organizations WHERE is_demo)").Scan(&demo); e != nil {
			log.Fatal("Run migrations before environment binding")
		}
		if demo && (env == "production" || env == "staging") {
			log.Fatal("Refusing to bind a database containing fictional fixtures")
		}
		result, e := tx.Exec(ctx, "INSERT INTO deployment_environment(name)VALUES($1)ON CONFLICT(singleton)DO UPDATE SET name=excluded.name WHERE deployment_environment.name=excluded.name", env)
		if e != nil || result.RowsAffected() != 1 {
			log.Fatal("Database already belongs to another environment; provision a separate database")
		}
		if _, e = tx.Exec(ctx, "INSERT INTO audit_logs(action,reason)VALUES('deployment.bound',$1)", "Explicit operator environment binding: "+env); e != nil {
			log.Fatal("Audit write failed")
		}
		if e = tx.Commit(ctx); e != nil {
			log.Fatal("Binding failed")
		}
		fmt.Println("Database environment bound")
	case "import-csv":
		args := flag.NewFlagSet("import-csv", flag.ExitOnError)
		file := args.String("file", "", "authorized CSV file")
		apply := args.Bool("apply", false, "apply a reviewed preview")
		args.Parse(os.Args[2:])
		input, e := os.Open(*file)
		if e != nil {
			log.Fatal("Open a local authorized CSV using --file")
		}
		defer input.Close()
		records, e := (importer.CSV{}).Read(input)
		if e != nil {
			log.Fatal(e)
		}
		preview, e := importer.Import(ctx, db, records, os.Getenv("IMPORT_SOURCE"), os.Getenv("IMPORT_AUTHORIZATION"), os.Getenv("IMPORT_OPERATOR"), *apply)
		json.NewEncoder(os.Stdout).Encode(preview)
		if e != nil {
			log.Fatal(e)
		}
	case "reverse-import":
		if len(os.Args) != 3 {
			log.Fatal("Use ops reverse-import BATCH_UUID")
		}
		if e = importer.Reverse(ctx, db, os.Args[2], os.Getenv("IMPORT_OPERATOR")); e != nil {
			log.Fatal(e)
		}
		fmt.Println("Draft import safely suspended; audit and provenance retained")
	case "backup-report":
		args := flag.NewFlagSet("backup-report", flag.ExitOnError)
		status := args.String("status", "", "succeeded or failed")
		digest := args.String("digest", "", "SHA-256 of the backup artifact")
		args.Parse(os.Args[2:])
		if (*status != "succeeded" && *status != "failed") || (*status == "succeeded" && len(*digest) != 64) {
			log.Fatal("Provide an actual backup status and artifact digest")
		}
		if _, e = db.Exec(ctx, "INSERT INTO backup_runs(status,artifact_digest)VALUES($1,$2)", *status, *digest); e != nil {
			log.Fatal("Backup status write failed")
		}
		fmt.Println("Backup result recorded")
	case "send-mail", "reminders":
		c, e := platform.ConfigFromEnv()
		if e != nil {
			log.Fatal(e)
		}
		app := platform.New(db, c)
		if os.Args[1] == "reminders" {
			e = app.QueueReminders(ctx)
		} else {
			if c.MailProvider != "resend" {
				log.Fatal("send-mail requires a real mail provider")
			}
			e = app.DeliverMail(ctx, mailer.Resend{APIKey: c.MailAPIKey, From: c.MailFrom})
		}
		if e != nil {
			log.Fatal("Mail operation failed")
		}
		fmt.Println("Mail operation completed; inspect operational health for delivery status")
	case "migrate":
		if e = migrations.Apply(ctx, db); e != nil {
			log.Fatal(e)
		}
		fmt.Println("Migrations applied")
	case "seed-demo":
		if (env != "development" && env != "test") || os.Getenv("DEMO_MODE") != "true" {
			log.Fatal("Demo fixtures require DEMO_MODE=true in a non-production environment")
		}
		tx, e := db.Begin(ctx)
		if e != nil {
			log.Fatal(e)
		}
		defer tx.Rollback(ctx)
		org := "d0000000-0000-4000-8000-000000000001"
		_, e = tx.Exec(ctx, "INSERT INTO organizations(id,name,description,website,publication_status,is_demo)VALUES($1,'DEMO Community Care Network','Fictional organisation for development testing only.','','published',true) ON CONFLICT DO NOTHING", org)
		if e != nil {
			log.Fatal(e)
		}
		names := []string{"DEMO — Community Health Centre", "DEMO — Family Care Clinic", "DEMO — Maternal Wellness Centre", "DEMO — Accessible Care Point", "DEMO — Community Learning Hub", "DEMO — Neighbourhood Support"}
		for i, name := range names {
			id := fmt.Sprintf("d1000000-0000-4000-8000-%012d", i+1)
			category := "healthcare"
			trust := "verified"
			cost := "free"
			if i == 1 {
				trust = "needs-reconfirmation"
				cost = "unknown"
			}
			if i == 2 {
				category = "maternal-child"
			}
			if i == 4 {
				category = "education"
				trust = "unverified"
				cost = "unknown"
			}
			if i == 5 {
				category = "community"
				trust = "under-review"
				cost = "unknown"
			}
			hours, _ := json.Marshal(map[string]string{"monday": "08:00-17:00", "tuesday": "08:00-17:00", "wednesday": "08:00-17:00", "thursday": "08:00-17:00", "friday": "08:00-17:00"})
			_, e = tx.Exec(ctx, `INSERT INTO services(id,organization_id,name,description,category,country,state,city,public_address,location,hours,cost,accessibility,trust_status,publication_status,service_status,source_category,last_verified_at,review_due_at,is_demo)VALUES($1,$2,$3,'Fictional sample service used to test directory search, accessibility filters and review workflows. This is not a real facility.',$4,'NG','Benue','Otukpo','DEMO address — not a real facility',ST_SetSRID(ST_MakePoint($5,$6),4326)::geography,$7,$8,ARRAY['step-free'],$9,'published','unknown','DEMO fixture',CASE WHEN $9='verified' THEN now()-interval '7 days' ELSE NULL END,CASE WHEN $9='verified' THEN now()+interval '83 days' ELSE now()-interval '2 days' END,true) ON CONFLICT DO NOTHING`, id, org, name, category, 8.132+float64(i)*.003, 7.192+float64(i)*.002, hours, cost, trust)
			if e != nil {
				log.Fatal(e)
			}
		}
		if e = tx.Commit(ctx); e != nil {
			log.Fatal(e)
		}
		fmt.Println("Six explicitly fictional DEMO services seeded; production searches exclude them")
	case "bootstrap":
		email := strings.ToLower(strings.TrimSpace(os.Getenv("OPERATOR_EMAIL")))
		password := os.Getenv("OPERATOR_PASSWORD")
		if !strings.Contains(email, "@") || len(password) < 16 {
			log.Fatal("Set OPERATOR_EMAIL and a unique OPERATOR_PASSWORD of at least 16 characters through private environment configuration")
		}
		tx, e := db.Begin(ctx)
		if e != nil {
			log.Fatal(e)
		}
		defer tx.Rollback(ctx)
		var id string
		var created bool
		e = tx.QueryRow(ctx, "INSERT INTO users(email,name,password_hash,role,email_verified)VALUES($1,'ReachAid operator',$2,'super_admin',true) ON CONFLICT(email)DO UPDATE SET role='super_admin',email_verified=true RETURNING id::text,(xmax=0)", email, auth.Hash(password)).Scan(&id, &created)
		if e != nil {
			log.Fatal(e)
		}
		_, e = tx.Exec(ctx, "INSERT INTO audit_logs(actor,action,resource_id,reason)VALUES($1,'operator.bootstrap',$1,'Explicit local operator command; no public setup endpoint')", id)
		if e != nil {
			log.Fatal(e)
		}
		if e = tx.Commit(ctx); e != nil {
			log.Fatal(e)
		}
		if created {
			fmt.Println("Operator created with the provided password.")
		} else {
			fmt.Println("Operator provisioned. An existing account's password was not changed.")
		}
	case "mail":
		if env == "production" || env == "staging" {
			log.Fatal("Local capture is disabled in production")
		}
		rows, e := db.Query(ctx, "SELECT u.email,m.kind,m.payload::text FROM mail_outbox m JOIN users u ON u.id=m.user_id ORDER BY m.created_at DESC LIMIT 20")
		if e != nil {
			log.Fatal(e)
		}
		defer rows.Close()
		for rows.Next() {
			var email, kind, payload string
			if e = rows.Scan(&email, &kind, &payload); e != nil {
				log.Fatal(e)
			}
			fmt.Println(email, kind, payload)
		}
	case "cleanup":
		_, e = db.Exec(ctx, "DELETE FROM sessions WHERE expires_at<now();DELETE FROM verification_tokens WHERE expires_at<now();DELETE FROM rate_limits WHERE expires_at<now();DELETE FROM mail_outbox WHERE created_at<now()-interval '7 days' AND status NOT IN('pending','sending')")
		if e != nil {
			log.Fatal(e)
		}
		fmt.Println("Expired ephemeral records removed")
	default:
		log.Fatal("Unknown operator command")
	}
}
