package directory

import (
	"fmt"
	"net/url"
	"strings"
	"time"
)

type Confirmation struct {
	ConfirmedAt time.Time `json:"confirmed_at"`
	ExpiresAt   time.Time `json:"expires_at"`
	Status      string    `json:"status"`
}

type Service struct {
	FeeInformation   string                  `json:"fee_information"`
	Confirmations    map[string]Confirmation `json:"field_confirmations"`
	ID               string                  `json:"id"`
	OrganizationID   string                  `json:"organization_id"`
	Organization     string                  `json:"organization"`
	Name             string                  `json:"name"`
	Description      string                  `json:"description"`
	Category         string                  `json:"category"`
	Country          string                  `json:"country"`
	State            string                  `json:"state"`
	City             string                  `json:"city"`
	Address          string                  `json:"public_address"`
	Website          string                  `json:"website"`
	Phone            string                  `json:"phone"`
	Eligibility      string                  `json:"eligibility"`
	Cost             string                  `json:"cost"`
	Accessibility    []string                `json:"accessibility"`
	Hours            map[string]string       `json:"hours"`
	TimeZone         string                  `json:"time_zone"`
	Languages        []string                `json:"languages"`
	TrustStatus      string                  `json:"trust_status"`
	SourceCategory   string                  `json:"source_category"`
	SourceURL        string                  `json:"source_url"`
	LastVerified     *time.Time              `json:"last_verified_at"`
	LastAvailability *time.Time              `json:"last_availability_at"`
	ReviewDue        *time.Time              `json:"review_due_at"`
	Updated          time.Time               `json:"updated_at"`
	Latitude         *float64                `json:"latitude"`
	Longitude        *float64                `json:"longitude"`
	Demo             bool                    `json:"is_demo"`
	ServiceStatus    string                  `json:"service_status"`
	Version          int                     `json:"version"`
	Stale            bool                    `json:"stale"`
	OpenNow          bool                    `json:"open_now"`
	MatchReasons     []string                `json:"match_reasons"`
}

func (s *Service) Enrich(now time.Time) {
	s.OpenNow = false
	s.Stale = s.ReviewDue == nil || !s.ReviewDue.After(now)
	for field, c := range s.Confirmations {
		c.Status = "current"
		if !c.ExpiresAt.After(now) {
			c.Status = "expired"
		}
		s.Confirmations[field] = c
	}
	if s.LastAvailability == nil || now.Sub(*s.LastAvailability) > 24*time.Hour {
		s.LastAvailability = nil
		s.ServiceStatus = "unknown"
	}
	if s.Stale && s.TrustStatus == "verified" {
		s.TrustStatus = "needs-reconfirmation"
	}
	if !s.Demo {
		if f, ok := s.Confirmations["fees"]; !ok || !f.ExpiresAt.After(now) {
			s.Cost = "unknown"
			s.FeeInformation = ""
		}
		if h, ok := s.Confirmations["hours"]; !ok || !h.ExpiresAt.After(now) {
			return
		}
	}
	loc, err := time.LoadLocation(s.TimeZone)
	if err != nil {
		return
	}
	local := now.In(loc)
	hours := s.Hours[strings.ToLower(local.Weekday().String())]
	parts := strings.Split(hours, "-")
	if len(parts) != 2 {
		return
	}
	a, e := time.Parse("15:04", parts[0])
	b, e2 := time.Parse("15:04", parts[1])
	if e != nil || e2 != nil {
		return
	}
	m := local.Hour()*60 + local.Minute()
	s.OpenNow = m >= a.Hour()*60+a.Minute() && m < b.Hour()*60+b.Minute()
}
func SafeURL(raw string) bool {
	if raw == "" {
		return true
	}
	u, e := url.Parse(raw)
	return e == nil && u.Scheme == "https" && u.Host != "" && u.User == nil
}
func Required(v string, min, max int) error {
	n := len([]rune(strings.TrimSpace(v)))
	if n < min || n > max {
		return fmt.Errorf("must contain %d–%d characters", min, max)
	}
	return nil
}
