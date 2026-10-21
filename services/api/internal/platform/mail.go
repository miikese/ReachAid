package platform

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"reachaid/api/internal/auth"
	"reachaid/api/internal/mailer"
)

type mailPayload struct {
	URL     string `json:"url,omitempty"`
	Subject string `json:"subject"`
	Text    string `json:"text"`
}

func (s *Server) enqueue(ctx context.Context, tx pgx.Tx, user, kind string, payload mailPayload) error {
	status := "captured"
	if s.Config.MailProvider == "resend" {
		status = "pending"
	}
	raw, e := json.Marshal(payload)
	if e != nil {
		return e
	}
	_, e = tx.Exec(ctx, "INSERT INTO mail_outbox(user_id,kind,payload,status)VALUES($1,$2,$3,$4)", user, kind, raw, status)
	return e
}
func (s *Server) tokenInTx(ctx context.Context, tx pgx.Tx, id, purpose string) error {
	token := auth.Token()
	if _, e := tx.Exec(ctx, "DELETE FROM verification_tokens WHERE user_id=$1 AND purpose=$2", id, purpose); e != nil {
		return e
	}
	// Prevent retries of superseded tokens, including a leased but not yet sent message.
	if _, e := tx.Exec(ctx, "UPDATE mail_outbox SET status='expired',payload='{}' WHERE user_id=$1 AND kind=$2 AND status IN('captured','pending','sending')", id, purpose); e != nil {
		return e
	}
	if _, e := tx.Exec(ctx, "INSERT INTO verification_tokens(id,user_id,purpose,expires_at)VALUES($1,$2,$3,now()+interval '1 hour')", digest(token), id, purpose); e != nil {
		return e
	}
	page, subject := "/verify-email/?token=", "Confirm your ReachAid email"
	if purpose == "reset" {
		page, subject = "/reset-password/?token=", "Reset your ReachAid password"
	}
	link := s.Config.Origin + page + token
	return s.enqueue(ctx, tx, id, purpose, mailPayload{URL: link, Subject: subject, Text: subject + "\n\n" + link + "\n\nThis single-use link expires in one hour. If you did not request it, ignore this email."})
}
func (s *Server) mailToken(r *http.Request, id, purpose string) error {
	if s.Config.Live() && s.Config.MailProvider != "resend" {
		return bad(503, "Account email is unavailable. Contact the platform operator.")
	}
	tx, e := s.DB.Begin(r.Context())
	if e != nil {
		return e
	}
	defer tx.Rollback(r.Context())
	if e = s.tokenInTx(r.Context(), tx, id, purpose); e != nil {
		return e
	}
	return tx.Commit(r.Context())
}
func (s *Server) notify(ctx context.Context, tx pgx.Tx, user, kind string) error {
	if user == "" {
		return nil
	}
	return s.enqueue(ctx, tx, user, kind, mailPayload{Subject: "ReachAid account update", Text: "There is an update to your ReachAid " + kind + ". Sign in to review the decision and any requested next steps: " + s.Config.Origin + "/provider/\n\nPrivate verification material is never included in notification emails."})
}

// DeliverMail leases a bounded batch. Provider idempotency covers a crash after acceptance.
// Success means provider acceptance, not confirmed inbox delivery.
func (s *Server) DeliverMail(ctx context.Context, sender mailer.Sender) error {
	if s.Config.MailProvider != "resend" {
		return nil
	}
	for i := 0; i < 20; i++ {
		var id, to, kind string
		var raw []byte
		var attempts int
		tx, e := s.DB.Begin(ctx)
		if e != nil {
			return e
		}
		e = tx.QueryRow(ctx, `SELECT m.id::text,coalesce(m.recipient_email,u.email),m.kind,m.payload,m.attempts FROM mail_outbox m LEFT JOIN users u ON u.id=m.user_id WHERE (m.recipient_email IS NOT NULL OR u.id IS NOT NULL) AND m.expires_at>now() AND m.attempts<5 AND ((m.status='pending' AND m.next_attempt_at<=now()) OR (m.status='sending' AND m.lease_until<now())) ORDER BY m.created_at FOR UPDATE OF m SKIP LOCKED LIMIT 1`).Scan(&id, &to, &kind, &raw, &attempts)
		if e == pgx.ErrNoRows {
			tx.Rollback(ctx)
			break
		}
		if e != nil {
			tx.Rollback(ctx)
			return e
		}
		if _, e = tx.Exec(ctx, "UPDATE mail_outbox SET status='sending',attempts=attempts+1,lease_until=now()+interval '1 minute' WHERE id=$1", id); e != nil {
			tx.Rollback(ctx)
			return e
		}
		if e = tx.Commit(ctx); e != nil {
			return e
		}
		var p mailPayload
		deliveryErr := json.Unmarshal(raw, &p)
		providerID := ""
		if deliveryErr == nil {
			providerID, deliveryErr = sender.Send(ctx, mailer.Message{ID: id, To: to, Subject: p.Subject, Text: p.Text})
		}
		status, lastError := "delivered", ""
		if deliveryErr != nil {
			status = "pending"
			lastError = "delivery attempt failed"
			if attempts+1 >= 5 {
				status = "failed"
			}
		}
		// CAS prevents a superseded token or another worker's lease from being resurrected.
		_, e = s.DB.Exec(ctx, "UPDATE mail_outbox SET status=$2,last_error=$3,provider_id=$4,delivered_at=CASE WHEN $2='delivered' THEN now() END,next_attempt_at=$5,lease_until=NULL,payload=CASE WHEN $2='delivered' THEN '{}'::jsonb ELSE payload END WHERE id=$1 AND status='sending' AND attempts=$6", id, status, lastError, providerID, time.Now().Add(time.Duration(1<<attempts)*time.Minute), attempts+1)
		if e != nil {
			return fmt.Errorf("mail job status update failed")
		}
	}
	_, e := s.DB.Exec(ctx, "UPDATE mail_outbox SET status=CASE WHEN attempts>=5 THEN 'failed' ELSE 'expired' END,payload='{}',lease_until=NULL WHERE (expires_at<=now() AND status IN('captured','pending','sending')) OR (status='sending' AND lease_until<now() AND attempts>=5)")
	return e
}

// QueueReminders is scheduled by the operator; deduplication survives restarts.
func (s *Server) QueueReminders(ctx context.Context) error {
	status := "captured"
	if s.Config.MailProvider == "resend" {
		status = "pending"
	}
	payload, _ := json.Marshal(mailPayload{Subject: "ReachAid information needs reconfirmation", Text: "Please review your organization workspace and submit current evidence for information due for reconfirmation: " + s.Config.Origin + "/provider/"})
	_, e := s.DB.Exec(ctx, `INSERT INTO mail_outbox(user_id,kind,payload,status,dedup_key,expires_at) SELECT m.user_id,'reverification reminder',$1,$2,'reverify/'||s.id::text||'/'||s.review_due_at::text||'/'||m.user_id::text,now()+interval '24 hours' FROM services s JOIN organizations o ON o.id=s.organization_id JOIN organization_memberships m ON m.organization_id=o.id JOIN users u ON u.id=m.user_id WHERE s.is_demo=$3 AND s.publication_status='published' AND o.publication_status='published' AND s.review_due_at<now()+interval '7 days' AND m.role IN('owner','editor') AND u.email_verified AND NOT u.suspended ON CONFLICT DO NOTHING`, payload, status, s.Config.Demo)
	return e
}
