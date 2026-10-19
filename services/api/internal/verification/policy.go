package verification

import (
	"errors"
	"time"
)

const FreshnessDays = 90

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
	if len([]rune(reason)) < 15 {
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
