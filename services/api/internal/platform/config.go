package platform

import (
	"context"
	"encoding/base64"
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"reachaid/api/migrations"
)

func ConfigFromEnv() (Config, error) {
	c := Config{Env: os.Getenv("APP_ENV"), Origin: os.Getenv("PUBLIC_ORIGIN"), StaticDir: os.Getenv("WEB_DIR"), RateSecret: os.Getenv("RATE_LIMIT_SECRET"), Demo: os.Getenv("DEMO_MODE") == "true", MailProvider: os.Getenv("MAIL_PROVIDER"), MailFrom: os.Getenv("MAIL_FROM"), MailAPIKey: os.Getenv("RESEND_API_KEY"), MFAKey: os.Getenv("MFA_ENCRYPTION_KEY"), RegistrationOpen: os.Getenv("PUBLIC_REGISTRATION") == "true"}
	c.ReleaseState = os.Getenv("RELEASE_STATE")
	if c.ReleaseState == "" {
		c.ReleaseState = "staging"
		if c.Env == "production" {
			c.ReleaseState = "pilot"
		}
	}
	if raw := os.Getenv("TRUSTED_PROXY_CIDRS"); raw != "" {
		c.TrustedProxyCIDRs = strings.Split(raw, ",")
	}
	if c.Env == "" {
		c.Env = "development"
	}
	if c.Origin == "" {
		c.Origin = "http://127.0.0.1:3200"
	}
	if c.MailProvider == "" {
		c.MailProvider = "capture"
	}
	c.FreshnessDays, _ = strconv.Atoi(os.Getenv("FRESHNESS_DAYS"))
	if c.FreshnessDays == 0 {
		c.FreshnessDays = 90
	}
	if c.Env == "development" || c.Env == "test" {
		c.RegistrationOpen = true
	}
	if e := c.Validate(); e != nil {
		return c, e
	}
	if os.Getenv("DATABASE_URL") == "" {
		return c, fmt.Errorf("DATABASE_URL must be explicit")
	}
	if c.Live() {
		dbURL, e := url.Parse(os.Getenv("DATABASE_URL"))
		if e != nil || dbURL.Host == "" {
			return c, fmt.Errorf("live DATABASE_URL must be a PostgreSQL URL")
		}
		if dbURL.Query().Get("sslmode") != "verify-full" && os.Getenv("DATABASE_PRIVATE_NETWORK") != "true" {
			return c, fmt.Errorf("remote databases require sslmode=verify-full; document private transport with DATABASE_PRIVATE_NETWORK=true only on an isolated network")
		}
	}
	if c.RegistrationOpen && c.Live() && os.Getenv("MAIL_DELIVERY_APPROVED") != "true" {
		return c, fmt.Errorf("registration requires MAIL_DELIVERY_APPROVED after real delivery and recovery testing")
	}
	return c, nil
}

func (c Config) Live() bool { return c.Env == "production" || c.Env == "staging" }
func (c Config) Validate() error {
	if c.Env == "staging" && c.ReleaseState == "public" {
		return fmt.Errorf("staging access cannot be public")
	}
	if c.ReleaseState != "" && c.ReleaseState != "staging" && c.ReleaseState != "pilot" && c.ReleaseState != "public" {
		return fmt.Errorf("RELEASE_STATE must be staging, pilot or public")
	}
	for _, raw := range c.TrustedProxyCIDRs {
		_, network, e := net.ParseCIDR(strings.TrimSpace(raw))
		if e != nil {
			return fmt.Errorf("invalid trusted proxy CIDR")
		}
		ones, _ := network.Mask.Size()
		if ones == 0 {
			return fmt.Errorf("do not trust the entire internet as a proxy")
		}
	}
	if c.Env != "development" && c.Env != "test" && c.Env != "staging" && c.Env != "production" {
		return fmt.Errorf("APP_ENV must be development, test, staging or production")
	}
	u, e := url.Parse(c.Origin)
	if e != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Path != "" || (u.Scheme != "http" && u.Scheme != "https") {
		return fmt.Errorf("PUBLIC_ORIGIN must be an exact HTTP(S) origin without a path")
	}
	if len(c.RateSecret) < 32 || strings.Contains(c.RateSecret, "REPLACE_") {
		return fmt.Errorf("RATE_LIMIT_SECRET requires at least 32 random characters")
	}
	if c.FreshnessDays < 1 || c.FreshnessDays > 365 {
		return fmt.Errorf("FRESHNESS_DAYS must be between 1 and 365")
	}
	if c.MailProvider != "capture" && c.MailProvider != "resend" {
		return fmt.Errorf("MAIL_PROVIDER must be capture or resend")
	}
	if c.MailProvider == "resend" {
		if _, valid := email(c.MailFrom); !valid || c.MailAPIKey == "" {
			return fmt.Errorf("resend requires MAIL_FROM and RESEND_API_KEY")
		}
	}
	if c.Live() {
		if c.Demo || u.Scheme != "https" {
			return fmt.Errorf("staging and production require HTTPS and forbid demo mode")
		}
		key, e := base64.StdEncoding.DecodeString(c.MFAKey)
		if e != nil || len(key) != 32 {
			return fmt.Errorf("MFA_ENCRYPTION_KEY must be a base64 encoded 32-byte random key")
		}
		if c.RegistrationOpen && c.MailProvider != "resend" {
			return fmt.Errorf("public registration requires real transactional mail")
		}
	}
	return nil
}

// ValidateDatabase refuses incomplete migrations, cross-environment reuse and fixture contamination.
func ValidateDatabase(ctx context.Context, db *pgxpool.Pool, c Config) error {
	if e := migrations.Check(ctx, db); e != nil {
		return e
	}
	var env string
	err := db.QueryRow(ctx, "SELECT name FROM deployment_environment WHERE singleton").Scan(&env)
	if err != nil && err != pgx.ErrNoRows {
		return fmt.Errorf("database environment binding is unavailable")
	}
	if env != "" && env != c.Env {
		return fmt.Errorf("database is bound to a different environment")
	}
	if !c.Live() {
		return nil
	}
	if env != c.Env {
		return fmt.Errorf("database must be explicitly bound to this environment with ops bind-environment")
	}
	var unsafe bool
	if e := db.QueryRow(ctx, "SELECT r.rolsuper OR EXISTS(SELECT 1 FROM pg_tables t WHERE t.schemaname='public' AND t.tableowner=current_user) FROM pg_roles r WHERE r.rolname=current_user").Scan(&unsafe); e != nil {
		return e
	}
	if unsafe {
		return fmt.Errorf("live runtime database role must not be a superuser or own application tables")
	}
	var demo bool
	if e := db.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM services WHERE is_demo) OR EXISTS(SELECT 1 FROM organizations WHERE is_demo)").Scan(&demo); e != nil {
		return e
	}
	if demo {
		return fmt.Errorf("live database contains demo fixtures; provision a separate empty database")
	}
	return nil
}
