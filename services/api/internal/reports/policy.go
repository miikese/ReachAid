package reports

var Categories = map[string]bool{"phone": true, "location": true, "service": true, "hours": true, "unavailable": true, "accessibility": true, "existence": true, "other": true}
var States = map[string]bool{"triaged": true, "under-review": true, "resolved": true, "rejected": true, "duplicate": true}

func Transition(from, to string) bool {
	if !States[to] || from == to {
		return false
	}
	switch from {
	case "submitted":
		return true
	case "triaged":
		return to != "triaged"
	case "under-review":
		return to == "resolved" || to == "rejected" || to == "duplicate"
	}
	return false
}
