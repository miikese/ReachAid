package reports

import "testing"

func TestModerationTransitions(t *testing.T) {
	if !Transition("submitted", "triaged") || !Transition("under-review", "resolved") || Transition("resolved", "under-review") || Transition("submitted", "published") || Transition("triaged", "triaged") {
		t.Fatal("moderation transition policy")
	}
}
