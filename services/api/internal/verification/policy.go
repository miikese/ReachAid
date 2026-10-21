package verification

import (
	"errors"
	"strings"
	"time"
)

const FreshnessDays = 90

var FieldDays = map[string]int{"identity": 365, "contact": 90, "hours": 30, "services": 90, "accessibility": 180, "availability": 1, "fees": 90}

func Decision(current, next, reason, reviewer, submitter string, member bool) error {
	if current != "submitted" {
		return errors.New("this request has already been reviewed")
	}
	if reviewer == submitter || member {
		return errors.New("reviewers cannot review their own organisation")
	}
	if next != "approved" && next != "rejected" && next != "needs-information" {
		return errors.New("invalid decision")
	}
	if len([]rune(strings.TrimSpace(reason))) < 15 || len([]rune(reason)) > 2000 {
		return errors.New("a documented decision reason is required")
	}
	return nil
}
func Due(now time.Time, days int) time.Time {
	if days < 1 {
		days = FreshnessDays
	}
	return now.Add(time.Duration(days) * 24 * time.Hour)
}
