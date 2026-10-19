package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"log"
	"os"
	"reachaid/api/internal/auth"
	"reachaid/api/migrations"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Use: ops migrate|seed-demo|bootstrap|mail|cleanup")
	}
	ctx := context.Background()
	db, e := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if e != nil {
		log.Fatal("Database configuration failed")
	}
	defer db.Close()
	switch os.Args[1] {
	case "migrate":
		if e = migrations.Apply(ctx, db); e != nil {
			log.Fatal(e)
		}
		fmt.Println("Migrations applied")
	case "seed-demo":
		if os.Getenv("APP_ENV") == "production" || os.Getenv("DEMO_MODE") != "true" {
			log.Fatal("Demo fixtures require DEMO_MODE=true in a non-production environment")
		}
		tx, e := db.Begin(ctx)
		if e != nil {
			log.Fatal(e)
		}
		defer tx.Rollback(ctx)
		org := "d0000000-0000-4000-8000-000000000001"
		_, e = tx.Exec(ctx, "INSERT INTO organizations(id,name,description,website,publication_status)VALUES($1,'DEMO Community Care Network','Fictional organisation for development testing only.','','published') ON CONFLICT DO NOTHING", org)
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
		if os.Getenv("APP_ENV") == "production" {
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
		_, e = db.Exec(ctx, "DELETE FROM sessions WHERE expires_at<now();DELETE FROM verification_tokens WHERE expires_at<now();DELETE FROM rate_limits WHERE expires_at<now();DELETE FROM mail_outbox WHERE created_at<now()-interval '24 hours'")
		if e != nil {
			log.Fatal(e)
		}
		fmt.Println("Expired ephemeral records removed")
	default:
		log.Fatal("Unknown operator command")
	}
}
