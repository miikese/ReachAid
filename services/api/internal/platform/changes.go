package platform

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"time"

	"reachaid/api/internal/directory"
	"reachaid/api/internal/verification"
)

type serviceProposal struct {
	Cost           *string            `json:"cost,omitempty"`
	FeeInformation *string            `json:"fee_information,omitempty"`
	Name           string             `json:"name"`
	Description    string             `json:"description"`
	Version        int                `json:"version"`
	Phone          *string            `json:"phone,omitempty"`
	Website        *string            `json:"website,omitempty"`
	Hours          *map[string]string `json:"hours,omitempty"`
	Accessibility  *[]string          `json:"accessibility,omitempty"`
	EvidenceURL    string             `json:"evidence_url,omitempty"`
}

func (p serviceProposal) validate() error {
	if p.Cost != nil && *p.Cost != "unknown" && *p.Cost != "free" && *p.Cost != "paid" && *p.Cost != "sliding-scale" {
		return bad(400, "Choose a supported fee category.")
	}
	if p.FeeInformation != nil && len(*p.FeeInformation) > 1000 {
		return bad(400, "Use at most 1,000 characters of public fee information.")
	}
	if directory.Required(p.Name, 3, 160) != nil || directory.Required(p.Description, 15, 3000) != nil || p.Version < 1 {
		return bad(400, "Use a valid name, description and current version.")
	}
	if p.Phone != nil && *p.Phone != "" && !regexp.MustCompile(`^\+[1-9][0-9]{6,14}$`).MatchString(*p.Phone) {
		return bad(400, "Use an international phone number.")
	}
	if (p.Website != nil && (!directory.SafeURL(*p.Website) || len(*p.Website) > 1000)) || !directory.SafeURL(p.EvidenceURL) || len(p.EvidenceURL) > 1000 {
		return bad(400, "Use valid HTTPS references.")
	}
	if p.Hours != nil {
		if len(*p.Hours) > 7 {
			return bad(400, "Use at most seven days of hours.")
		}
		for day, h := range *p.Hours {
			if !strings.Contains("|monday|tuesday|wednesday|thursday|friday|saturday|sunday|", "|"+day+"|") || !regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]-([01][0-9]|2[0-3]):[0-5][0-9]$`).MatchString(h) || strings.Split(h, "-")[0] >= strings.Split(h, "-")[1] {
				return bad(400, "Use same-day opening hours such as 08:00-17:00.")
			}
		}
	}
	if p.Accessibility != nil {
		if len(*p.Accessibility) > 3 {
			return bad(400, "Too many accessibility options.")
		}
		for _, v := range *p.Accessibility {
			if v != "step-free" && v != "accessible-toilet" && v != "sign-language" {
				return bad(400, "Unsupported accessibility option.")
			}
		}
	}
	return nil
}
func (s *Server) changes(w http.ResponseWriter, r *http.Request, path string, u User) (bool, error) {
	ctx := r.Context()
	if path == "provider/change-requests" && r.Method == "GET" {
		rows, e := s.DB.Query(ctx, `SELECT jsonb_build_object('id',c.id,'service_id',c.service_id,'name',s.name,'status',c.status,'decision_reason',c.decision_reason,'created_at',c.created_at) FROM service_change_requests c JOIN services s ON s.id=c.service_id WHERE s.is_demo=$2 AND EXISTS(SELECT 1 FROM organization_memberships m WHERE m.organization_id=s.organization_id AND m.user_id=$1) ORDER BY c.created_at DESC LIMIT 100`, u.ID, s.Config.Demo)
		if e != nil {
			return true, e
		}
		return true, rawRows(w, rows, "items")
	}
	if strings.HasPrefix(path, "provider/services/") && r.Method == "PATCH" {
		id := strings.TrimPrefix(path, "provider/services/")
		item, e := s.getService(r, id, true)
		if e != nil {
			return true, e
		}
		if !u.Verified || !s.member(r, u.ID, item.OrganizationID) {
			return true, bad(403, "You cannot update another organization's service.")
		}
		var p serviceProposal
		if e = readJSON(w, r, &p); e != nil {
			return true, e
		}
		if e = p.validate(); e != nil {
			return true, e
		}
		tx, e := s.DB.Begin(ctx)
		if e != nil {
			return true, e
		}
		defer tx.Rollback(ctx)
		var version int
		if e = tx.QueryRow(ctx, "SELECT version FROM services WHERE id=$1 FOR UPDATE", id).Scan(&version); e != nil {
			return true, e
		}
		if p.Version != version {
			return true, bad(409, "This listing changed. Reload before proposing an update.")
		}
		var pending bool
		if e = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM service_change_requests WHERE service_id=$1 AND status='submitted')", id).Scan(&pending); e != nil {
			return true, e
		}
		if pending {
			return true, bad(409, "This service already has a pending change. Wait for the reviewer decision.")
		}
		raw, _ := json.Marshal(p)
		var request string
		if e = tx.QueryRow(ctx, "INSERT INTO service_change_requests(service_id,submitted_by,proposed,base_version)VALUES($1,$2,$3,$4)RETURNING id::text", id, u.ID, raw, p.Version).Scan(&request); e != nil {
			return true, e
		}
		if _, e = tx.Exec(ctx, "INSERT INTO audit_logs(actor,action,resource_id,reason)VALUES($1,'service.change-submitted',$2,'Proposed information queued; public data unchanged')", u.ID, id); e != nil {
			return true, e
		}
		if e = s.notify(ctx, tx, u.ID, "listing change submission"); e != nil {
			return true, e
		}
		if e = tx.Commit(ctx); e != nil {
			return true, e
		}
		respond(w, 202, map[string]string{"id": request, "message": "Proposed update submitted for independent review. Public information is unchanged."})
		return true, nil
	}
	if path == "admin/change-requests" && r.Method == "GET" {
		rows, e := s.DB.Query(ctx, `SELECT jsonb_build_object('id',c.id,'service_id',c.service_id,'name',s.name,'status',c.status,'proposed',c.proposed,'base_version',c.base_version,'decision_reason',c.decision_reason,'created_at',c.created_at) FROM service_change_requests c JOIN services s ON s.id=c.service_id WHERE s.is_demo=$1 ORDER BY (c.status='submitted') DESC,c.created_at LIMIT 100`, s.Config.Demo)
		if e != nil {
			return true, e
		}
		return true, rawRows(w, rows, "items")
	}
	if strings.HasPrefix(path, "admin/change-requests/") && strings.HasSuffix(path, "/decision") && r.Method == "POST" {
		id := strings.TrimSuffix(strings.TrimPrefix(path, "admin/change-requests/"), "/decision")
		if !UUID(id) {
			return true, bad(404, "Change request not found.")
		}
		var d reviewDecision
		if e := readJSON(w, r, &d); e != nil {
			return true, e
		}
		if d.Decision == "approved" && !d.IndependentlyChecked {
			return true, bad(400, "Confirm an independent check of the proposed information.")
		}
		tx, e := s.DB.Begin(ctx)
		if e != nil {
			return true, e
		}
		defer tx.Rollback(ctx)
		var org, service, submitter, status string
		var raw []byte
		var version, base int
		if e = tx.QueryRow(ctx, "SELECT s.organization_id::text,c.service_id::text FROM service_change_requests c JOIN services s ON s.id=c.service_id WHERE c.id=$1 AND s.is_demo=$2", id, s.Config.Demo).Scan(&org, &service); e != nil {
			return true, bad(404, "Change request not found.")
		}
		if _, e = tx.Exec(ctx, "SELECT id FROM organizations WHERE id=$1 FOR UPDATE", org); e != nil {
			return true, e
		}
		if e = tx.QueryRow(ctx, "SELECT coalesce(submitted_by::text,''),status,proposed,base_version FROM service_change_requests WHERE id=$1 FOR UPDATE", id).Scan(&submitter, &status, &raw, &base); e != nil {
			return true, e
		}
		if e = verification.Decision(status, d.Decision, d.Reason, u.ID, submitter, false); e != nil {
			return true, bad(409, e.Error())
		}
		if e = independent(r, tx, u.ID, submitter, org); e != nil {
			return true, e
		}
		if e = tx.QueryRow(ctx, "SELECT version FROM services WHERE id=$1 FOR UPDATE", service).Scan(&version); e != nil {
			return true, e
		}
		if d.Decision == "approved" {
			if base != version {
				return true, bad(409, "The listing changed after submission. Request a new proposal for its current version.")
			}
			var p serviceProposal
			if e = json.Unmarshal(raw, &p); e != nil {
				return true, e
			}
			if e = p.validate(); e != nil {
				return true, e
			}
			var hours, access any
			if p.Hours != nil {
				hours, _ = json.Marshal(*p.Hours)
			}
			if p.Accessibility != nil {
				access = *p.Accessibility
			}
			if _, e = tx.Exec(ctx, `UPDATE services SET name=$2,description=$3,phone=coalesce($4,phone),website=coalesce($5,website),hours=coalesce($6::jsonb,hours),accessibility=coalesce($7::text[],accessibility),cost=coalesce($8,cost),fee_information=coalesce($9,fee_information),version=version+1,updated_at=now() WHERE id=$1`, service, p.Name, p.Description, p.Phone, p.Website, hours, access, p.Cost, p.FeeInformation); e != nil {
				return true, e
			}
			// These are the exact fields the decision applies; unrelated freshness is never extended.
			fields := []string{"services"}
			if p.Cost != nil || p.FeeInformation != nil {
				fields = append(fields, "fees")
			}
			if p.Phone != nil || p.Website != nil {
				fields = append(fields, "contact")
			}
			if p.Hours != nil {
				fields = append(fields, "hours")
			}
			if p.Accessibility != nil {
				fields = append(fields, "accessibility")
			}
			for _, field := range fields {
				if _, e = tx.Exec(ctx, "INSERT INTO field_confirmations(service_id,field,expires_at,reviewer,evidence_type)VALUES($1,$2,$3,$4,'Independent reviewed change') ON CONFLICT(service_id,field)DO UPDATE SET confirmed_at=now(),expires_at=excluded.expires_at,reviewer=excluded.reviewer,evidence_type=excluded.evidence_type", service, field, time.Now().Add(time.Duration(verification.FieldDays[field])*24*time.Hour), u.ID); e != nil {
					return true, e
				}
			}
		}
		if _, e = tx.Exec(ctx, "UPDATE service_change_requests SET status=$2,decision_reason=$3,reviewed_by=$4,reviewed_at=now() WHERE id=$1", id, d.Decision, d.Reason, u.ID); e != nil {
			return true, e
		}
		if _, e = tx.Exec(ctx, "INSERT INTO audit_logs(actor,action,resource_id,previous_state,new_state,reason)VALUES($1,'service.change-decision',$2,$3,$4,$5)", u.ID, service, status, d.Decision, d.Reason); e != nil {
			return true, e
		}
		if e = s.notify(ctx, tx, submitter, "listing change decision"); e != nil {
			return true, e
		}
		if e = tx.Commit(ctx); e != nil {
			return true, e
		}
		s.message(w, "Independent change decision recorded.")
		return true, nil
	}
	return false, nil
}
