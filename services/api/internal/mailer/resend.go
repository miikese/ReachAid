// Package mailer isolates transactional mail from the chosen delivery service.
package mailer

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Message struct{ ID, To, Subject, Text string }
type Sender interface {
	Send(context.Context, Message) (string, error)
}
type Resend struct {
	APIKey, From string
	Client       *http.Client
}

// DeliveryError deliberately excludes provider bodies, addresses and credentials.
type DeliveryError struct{ Code int }

func (e DeliveryError) Error() string { return fmt.Sprintf("mail provider returned status %d", e.Code) }
func (r Resend) Send(ctx context.Context, m Message) (string, error) {
	body, e := json.Marshal(map[string]any{"from": r.From, "to": []string{m.To}, "subject": m.Subject, "text": m.Text})
	if e != nil {
		return "", e
	}
	req, e := http.NewRequestWithContext(ctx, "POST", "https://api.resend.com/emails", bytes.NewReader(body))
	if e != nil {
		return "", e
	}
	req.Header.Set("Authorization", "Bearer "+r.APIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", "reachaid/"+m.ID)
	client := r.Client
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	}
	response, e := client.Do(req)
	if e != nil {
		return "", fmt.Errorf("mail provider connection failed")
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return "", DeliveryError{response.StatusCode}
	}
	var result struct {
		ID string `json:"id"`
	}
	if json.NewDecoder(io.LimitReader(response.Body, 4096)).Decode(&result) != nil || result.ID == "" {
		return "", fmt.Errorf("invalid mail provider response")
	}
	return result.ID, nil
}
