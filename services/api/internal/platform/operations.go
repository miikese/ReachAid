package platform

import (
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"reachaid/api/internal/verification"
)

func (s *Server) recordConfirmations(r *http.Request, tx pgx.Tx, service, reviewer string, d reviewDecision) error {
	if len(d.ConfirmedFields) == 0 {
		if s.Config.Live() {
			return bad(400, "Identify the exact fields independently confirmed. Registry presence alone does not confirm services.")
		}
		// Legacy development tests confirm the service only, never identity, contacts or availability.
		d.ConfirmedFields = []string{"services"}
	}
	seen := map[string]bool{}
	for _, field := range d.ConfirmedFields {
		days, ok := verification.FieldDays[field]
		if !ok || seen[field] {
			return bad(400, "Choose unique supported confirmation fields.")
		}
		seen[field] = true
		if (field == "contact" || field == "availability") && (d.ContactCheckedAt == nil || d.ContactCheckedAt.After(time.Now()) || time.Since(*d.ContactCheckedAt) > 24*time.Hour) {
			return bad(400, "Contact and availability confirmation require a contact date within the past 24 hours.")
		}
		if _, e := tx.Exec(r.Context(), "INSERT INTO field_confirmations(service_id,field,expires_at,reviewer,evidence_type)VALUES($1,$2,$3,$4,'Independent verification') ON CONFLICT(service_id,field)DO UPDATE SET confirmed_at=now(),expires_at=excluded.expires_at,reviewer=excluded.reviewer,evidence_type=excluded.evidence_type", service, field, time.Now().Add(time.Duration(days)*24*time.Hour), reviewer); e != nil {
			return e
		}
	}
	if s.Config.Live() {
		if !seen["identity"] || !seen["contact"] || !seen["services"] {
			return bad(400, "Live publication requires independently confirmed identity, public contact and specific services.")
		}
		var contact bool
		if e := tx.QueryRow(r.Context(), "SELECT phone<>'' OR website<>'' FROM services WHERE id=$1", service).Scan(&contact); e != nil {
			return e
		}
		if !contact {
			return bad(400, "Add a public contact method before live publication.")
		}
	}
	if !seen["services"] {
		return bad(400, "Publication requires independent confirmation of the specific services offered.")
	}
	if seen["availability"] {
		if _, e := tx.Exec(r.Context(), "UPDATE services SET last_availability_at=$2 WHERE id=$1", service, d.ContactCheckedAt); e != nil {
			return e
		}
	}
	return nil
}
func (s *Server) operations(w http.ResponseWriter, r *http.Request, path string, u User) (bool, error) {
	if path != "admin/operations" || r.Method != "GET" {
		return false, nil
	}
	var pending, failed, expired, claims, changes, verifications, reports, stale int
	var oldest *time.Time
	e := s.DB.QueryRow(r.Context(), `SELECT count(*) FILTER(WHERE status IN('pending','sending')),count(*) FILTER(WHERE status='failed'),count(*) FILTER(WHERE status='expired' AND created_at>now()-interval '24 hours'),min(created_at) FILTER(WHERE status IN('pending','sending')) FROM mail_outbox`).Scan(&pending, &failed, &expired, &oldest)
	if e != nil {
		return true, e
	}
	e = s.DB.QueryRow(r.Context(), `SELECT (SELECT count(*) FROM organization_claims c JOIN organizations o ON o.id=c.organization_id WHERE c.status='submitted' AND o.is_demo=$1),(SELECT count(*) FROM service_change_requests c JOIN services s ON s.id=c.service_id WHERE c.status='submitted' AND s.is_demo=$1),(SELECT count(*) FROM verification_requests v JOIN services s ON s.id=v.service_id WHERE v.status='submitted' AND s.is_demo=$1),(SELECT count(*) FROM listing_reports r JOIN services s ON s.id=r.service_id WHERE r.status IN('submitted','triaged','under-review') AND s.is_demo=$1),(SELECT count(*) FROM services WHERE is_demo=$1 AND publication_status='published' AND (review_due_at<=now() OR review_due_at IS NULL))`, s.Config.Demo).Scan(&claims, &changes, &verifications, &reports, &stale)
	if e != nil {
		return true, e
	}
	alerts := []string{}
	if failed > 0 {
		alerts = append(alerts, "Email jobs exhausted retries; inspect sender configuration and provider dashboard.")
	}
	if oldest != nil && time.Since(*oldest) > 5*time.Minute {
		alerts = append(alerts, "Email queue is older than five minutes.")
	}
	if claims+changes+verifications > 20 {
		alerts = append(alerts, "Verification backlog exceeds 20 decisions.")
	}
	if reports > 10 {
		alerts = append(alerts, "Correction backlog exceeds 10 reports.")
	}
	var backupAt *time.Time
	var backupStatus string
	if e = s.DB.QueryRow(r.Context(), "SELECT max(created_at),coalesce((SELECT status FROM backup_runs ORDER BY created_at DESC LIMIT 1),'unknown') FROM backup_runs").Scan(&backupAt, &backupStatus); e != nil {
		return true, e
	}
	if backupAt == nil || time.Since(*backupAt) > 25*time.Hour || backupStatus != "succeeded" {
		alerts = append(alerts, "No successful backup report within 25 hours. Confirm offsite storage and restoration.")
	}
	s.metricsMu.Lock()
	if time.Since(s.metricsAt) > 5*time.Minute {
		s.metricsAt = time.Now()
		s.requests = 0
		s.errors = 0
	}
	requests, errors := s.requests, s.errors
	s.metricsMu.Unlock()
	if requests >= 5 && errors >= 5 && float64(errors)/float64(requests) > .05 {
		alerts = append(alerts, "API server errors exceed 5% of recent requests.")
	}
	respond(w, 200, map[string]any{"database": "reachable", "application": "responding", "email_provider": s.Config.MailProvider, "email_pending": pending, "email_failed": failed, "email_expired_24h": expired, "oldest_pending_at": oldest, "pending_claims": claims, "pending_changes": changes, "pending_verifications": verifications, "open_reports": reports, "stale_listings": stale, "alerts": alerts, "backups": "External backup job and restore drill must be checked by the operator; no automated success is asserted.", "checked_at": time.Now(), "api_requests_5m": requests, "api_errors_5m": errors, "last_backup_at": backupAt, "last_backup_status": backupStatus})
	return true, nil
}
