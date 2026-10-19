package verification

import (
	"testing"
	"time"
)

func TestIndependentReview(t *testing.T) {
	for _, tc := range []struct {
		name, state, next, reviewer, submitter string
		member, valid                          bool
	}{{"independent", "submitted", "approved", "reviewer", "provider", false, true}, {"self", "submitted", "approved", "same", "same", false, false}, {"colleague", "submitted", "approved", "reviewer", "provider", true, false}, {"terminal", "approved", "rejected", "reviewer", "provider", false, false}, {"invalid", "submitted", "verified", "reviewer", "provider", false, false}} {
		t.Run(tc.name, func(t *testing.T) {
			e := Decision(tc.state, tc.next, "Independent evidence checked against public register.", tc.reviewer, tc.submitter, tc.member)
			if (e == nil) != tc.valid {
				t.Fatalf("unexpected decision %v", e)
			}
		})
	}
	if Decision("submitted", "approved", "short", "a", "b", false) == nil {
		t.Fatal("missing reason")
	}
	now := time.Now()
	if !Due(now, 0).Equal(now.Add(90 * 24 * time.Hour)) {
		t.Fatal("freshness")
	}
}
