package directory

import (
	"testing"
	"time"
)

func TestFreshnessAndLocalHours(t *testing.T) {
	now := time.Date(2026, 10, 19, 8, 0, 0, 0, time.UTC)
	past := now.Add(-time.Hour)
	s := Service{TrustStatus: "verified", ReviewDue: &past, TimeZone: "Africa/Lagos", Hours: map[string]string{"monday": "08:00-17:00"}}
	s.Enrich(now)
	if !s.Stale || s.TrustStatus != "needs-reconfirmation" || !s.OpenNow {
		t.Fatal("staleness and timezone rules")
	}
	s.Enrich(now.Add(10 * time.Hour))
	if s.OpenNow {
		t.Fatal("closed hour matched")
	}
}
func TestSafeReferences(t *testing.T) {
	for _, u := range []string{"javascript:alert(1)", "http://example.com", "https://user:pass@example.com", "//example.com"} {
		if SafeURL(u) {
			t.Fatalf("unsafe URL %s", u)
		}
	}
	if !SafeURL("https://example.com/source") || !SafeURL("") {
		t.Fatal("valid URL rejected")
	}
}
