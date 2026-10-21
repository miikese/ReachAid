package mailer

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestResendRequestAndSafeErrors(t *testing.T) {
	code := 200
	sender := Resend{From: "sender@example.test", APIKey: "private-key", Client: &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		if r.URL.String() != "https://api.resend.com/emails" || r.Header.Get("Authorization") != "Bearer private-key" || r.Header.Get("Idempotency-Key") != "reachaid/message-1" {
			t.Fatal("request configuration")
		}
		body, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(body), "person@example.test") {
			t.Fatal("missing recipient")
		}
		response := `{"id":"mail-1"}`
		if code != 200 {
			response = `{"error":"private provider response and token"}`
		}
		return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader(response))}, nil
	})}}
	msg := Message{ID: "message-1", To: "person@example.test", Subject: "Account confirmation", Text: "Private verification link"}
	if id, e := sender.Send(context.Background(), msg); e != nil || id != "mail-1" {
		t.Fatal(id, e)
	}
	code = 429
	if _, e := sender.Send(context.Background(), msg); e == nil || strings.Contains(e.Error(), "private") {
		t.Fatal("provider content leaked", e)
	}
}
