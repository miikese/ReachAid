package platform

import (
	"encoding/json"
	"net/http"
	"reachaid/api/internal/directory"
	"regexp"
	"strings"
)

func (s *Server) member(r *http.Request, user, org string) bool {
	if !UUID(org) {
		return false
	}
	var yes bool
	e := s.DB.QueryRow(r.Context(), "SELECT EXISTS(SELECT 1 FROM organization_memberships WHERE user_id=$1 AND organization_id=$2 AND role IN('owner','editor'))", user, org).Scan(&yes)
	return e == nil && yes
}
func (s *Server) provider(w http.ResponseWriter, r *http.Request, path string) error {
	u, e := s.authorize(r)
	if e != nil {
		return e
	}
	if s.Config.Live() && privilegedRole(u.Role) && r.Method != "GET" {
		if e = s.privileged(r, u); e != nil {
			return e
		}
	}
	ctx := r.Context()
	if handled, e := s.appeals(w, r, path, u); handled {
		return e
	}
	if handled, e := s.team(w, r, path, u); handled {
		return e
	}
	if handled, e := s.claims(w, r, path, u); handled {
		return e
	}
	if handled, e := s.changes(w, r, path, u); handled {
		return e
	}
	if path == "provider/organizations" && r.Method == "GET" {
		rows, e := s.DB.Query(ctx, "SELECT jsonb_build_object('id',o.id,'name',o.name,'description',o.description,'website',o.website,'publication_status',o.publication_status,'role',m.role) FROM organizations o JOIN organization_memberships m ON m.organization_id=o.id WHERE m.user_id=$1 AND o.is_demo=$2 ORDER BY o.name", u.ID, s.Config.Demo)
		if e != nil {
			return e
		}
		return rawRows(w, rows, "items")
	}
	if path == "provider/organizations" && r.Method == "POST" {
		if !u.Verified {
			return bad(403, "Verify your email before representing an organisation.")
		}
		var d struct {
			Name, Description, Website string
			FacilityIdentifier         string `json:"facility_identifier"`
			FacilityCategory           string `json:"facility_category"`
			OwnershipType              string `json:"ownership_type"`
		}
		if e = readJSON(w, r, &d); e != nil {
			return e
		}
		if directory.Required(d.Name, 3, 160) != nil || directory.Required(d.Description, 10, 2000) != nil || !directory.SafeURL(d.Website) {
			return bad(400, "Add an organisation name, description and valid HTTPS website.")
		}
		tx, e := s.DB.Begin(ctx)
		if e != nil {
			return e
		}
		defer tx.Rollback(ctx)
		if len(d.FacilityIdentifier) > 100 || len(d.FacilityCategory) > 100 {
			return bad(400, "Facility identifiers and categories must be at most 100 characters.")
		}
		if d.FacilityCategory == "" {
			d.FacilityCategory = "unspecified"
		}
		if d.OwnershipType == "" {
			d.OwnershipType = "unknown"
		}
		if d.OwnershipType != "unknown" && d.OwnershipType != "public" && d.OwnershipType != "private" && d.OwnershipType != "nonprofit" {
			return bad(400, "Choose a valid ownership type.")
		}
		if _, e = tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtext(lower(trim($1))))", d.Name); e != nil {
			return e
		}
		var duplicate bool
		if e = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM organizations WHERE is_demo=$1 AND (lower(trim(name))=lower(trim($2)) OR ($3<>'' AND facility_identifier=$3)))", s.Config.Demo, d.Name, d.FacilityIdentifier).Scan(&duplicate); e != nil {
			return e
		}
		if duplicate {
			return bad(409, "An organization with this name or facility identifier exists. Search for it and request ownership.")
		}
		var id string
		e = tx.QueryRow(ctx, "INSERT INTO organizations(name,description,website,is_demo,facility_identifier,facility_category,ownership_type)VALUES($1,$2,$3,$4,$5,$6,$7)RETURNING id::text", strings.TrimSpace(d.Name), d.Description, d.Website, s.Config.Demo, d.FacilityIdentifier, d.FacilityCategory, d.OwnershipType).Scan(&id)
		if e != nil {
			return e
		}
		if _, e = tx.Exec(ctx, "INSERT INTO organization_memberships(user_id,organization_id,role)VALUES($1,$2,'owner')", u.ID, id); e != nil {
			return e
		}
		if _, e = tx.Exec(ctx, "INSERT INTO audit_logs(actor,action,resource_id,reason)VALUES($1,'organization.created',$2,'Unverified organisation draft created')", u.ID, id); e != nil {
			return e
		}
		if e = tx.Commit(ctx); e != nil {
			return e
		}
		respond(w, 201, map[string]string{"id": id, "message": "Draft organisation created. Ownership does not verify its services."})
		return nil
	}
	if path == "provider/services" && r.Method == "GET" {
		items, e := s.readServices(r, publicSelect+" WHERE s.is_demo=$1 AND s.organization_id IN(SELECT organization_id FROM organization_memberships WHERE user_id=$2) ORDER BY s.created_at DESC", s.Config.Demo, u.ID)
		if e != nil {
			return e
		}
		respond(w, 200, map[string]any{"items": items})
		return nil
	}
	if path == "provider/services" && r.Method == "POST" {
		var d struct {
			OrganizationID                                                                                string `json:"organization_id"`
			Name, Description, Category, Country, State, City, Address, Website, Phone, Eligibility, Cost string
			Accessibility                                                                                 []string
			Hours                                                                                         map[string]string
			Latitude, Longitude                                                                           *float64
		}
		if e = readJSON(w, r, &d); e != nil {
			return e
		}
		if !u.Verified || !s.member(r, u.ID, d.OrganizationID) {
			return bad(403, "An approved organisation membership and verified email are required.")
		}
		if directory.Required(d.Name, 3, 160) != nil || directory.Required(d.Description, 15, 3000) != nil || directory.Required(d.City, 2, 100) != nil || directory.Required(d.State, 2, 100) != nil || len(d.Address) > 300 || !directory.SafeURL(d.Website) || len(d.Eligibility) > 1000 {
			return bad(400, "Check the name, description, location and website fields.")
		}
		if d.Phone != "" && !regexp.MustCompile(`^\+[1-9][0-9]{6,14}$`).MatchString(d.Phone) {
			return bad(400, "Use an international phone number, or leave it unconfirmed.")
		}
		if d.Cost == "" {
			d.Cost = "unknown"
		}
		if !strings.Contains("|unknown|free|paid|sliding-scale|", "|"+d.Cost+"|") {
			return bad(400, "Choose a supported cost option.")
		}
		if d.Country == "" {
			d.Country = "NG"
		}
		if d.Country != "NG" {
			return bad(400, "This release supports Nigerian organisation submissions.")
		}
		var category bool
		if e = s.DB.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM categories WHERE id=$1)", d.Category).Scan(&category); e != nil {
			return e
		}
		if !category {
			return bad(400, "Choose a supported category.")
		}
		if len(d.Accessibility) > 5 {
			return bad(400, "Too many accessibility options.")
		}
		for _, v := range d.Accessibility {
			if v != "step-free" && v != "accessible-toilet" && v != "sign-language" {
				return bad(400, "Unsupported accessibility option.")
			}
		}
		var lat, lng any
		if d.Latitude != nil && d.Longitude != nil {
			if *d.Latitude < -90 || *d.Latitude > 90 || *d.Longitude < -180 || *d.Longitude > 180 {
				return bad(400, "Invalid coordinates.")
			}
			lat = *d.Latitude
			lng = *d.Longitude
		}
		if len(d.Hours) > 7 {
			return bad(400, "Invalid opening hours.")
		}
		for day, v := range d.Hours {
			if !strings.Contains("|monday|tuesday|wednesday|thursday|friday|saturday|sunday|", "|"+day+"|") || !regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]-([01][0-9]|2[0-3]):[0-5][0-9]$`).MatchString(v) {
				return bad(400, "Use opening hours such as 08:00-17:00.")
			}
		}
		if d.Eligibility == "" {
			d.Eligibility = "Contact the organisation to confirm eligibility."
		}
		hours, _ := json.Marshal(d.Hours)
		if d.Hours == nil {
			hours = []byte("{}")
		}
		if d.Accessibility == nil {
			d.Accessibility = []string{}
		}
		var id string
		e = s.DB.QueryRow(ctx, `INSERT INTO services(organization_id,name,description,category,country,state,city,public_address,website,phone,eligibility,cost,accessibility,hours,location,is_demo)VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,CASE WHEN $15::float8 IS NULL THEN NULL ELSE ST_SetSRID(ST_MakePoint($16,$15),4326)::geography END,$17)RETURNING id::text`, d.OrganizationID, strings.TrimSpace(d.Name), d.Description, d.Category, d.Country, d.State, d.City, d.Address, d.Website, d.Phone, d.Eligibility, d.Cost, d.Accessibility, hours, lat, lng, s.Config.Demo).Scan(&id)
		if e != nil {
			return e
		}
		respond(w, 201, map[string]string{"id": id, "message": "Service draft saved. Submit evidence for independent review before publication."})
		return nil
	}
	if path == "provider/verification-requests" && r.Method == "GET" {
		rows, e := s.DB.Query(ctx, "SELECT jsonb_build_object('id',v.id,'service_id',v.service_id,'name',s.name,'status',v.status,'decision_reason',v.decision_reason,'created_at',v.created_at) FROM verification_requests v JOIN services s ON s.id=v.service_id WHERE EXISTS(SELECT 1 FROM organization_memberships m WHERE m.organization_id=v.organization_id AND m.user_id=$1) ORDER BY v.created_at DESC LIMIT 100", u.ID)
		if e != nil {
			return e
		}
		return rawRows(w, rows, "items")
	}
	if path == "provider/verification-requests" && r.Method == "POST" {
		var d struct {
			ServiceID      string `json:"service_id"`
			SourceCategory string `json:"source_category"`
			EvidenceURL    string `json:"evidence_url"`
			PrivateNote    string `json:"private_note"`
		}
		if e = readJSON(w, r, &d); e != nil {
			return e
		}
		item, e := s.getService(r, d.ServiceID, true)
		if e != nil {
			return e
		}
		if !u.Verified || !s.member(r, u.ID, item.OrganizationID) {
			return bad(403, "You cannot submit evidence for this organisation.")
		}
		if d.EvidenceURL == "" || !directory.SafeURL(d.EvidenceURL) || directory.Required(d.SourceCategory, 3, 80) != nil || directory.Required(d.PrivateNote, 15, 2000) != nil {
			return bad(400, "Add an HTTPS evidence reference, source category and review note. Do not submit personal IDs or clinical records.")
		}
		tx, e := s.DB.Begin(ctx)
		if e != nil {
			return e
		}
		defer tx.Rollback(ctx)
		if _, e = tx.Exec(ctx, "SELECT id FROM services WHERE id=$1 FOR UPDATE", item.ID); e != nil {
			return e
		}
		var exists bool
		if e = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM verification_requests WHERE service_id=$1 AND status='submitted')", item.ID).Scan(&exists); e != nil {
			return e
		}
		if exists {
			return bad(409, "This service already has a pending review.")
		}
		var id string
		e = tx.QueryRow(ctx, "INSERT INTO verification_requests(organization_id,service_id,submitted_by,source_category,evidence_url,private_note)VALUES($1,$2,$3,$4,$5,$6) RETURNING id::text", item.OrganizationID, item.ID, u.ID, d.SourceCategory, d.EvidenceURL, d.PrivateNote).Scan(&id)
		if e != nil {
			return e
		}
		if _, e = tx.Exec(ctx, "UPDATE services SET trust_status=CASE WHEN publication_status='draft' THEN 'under-review' ELSE trust_status END,updated_at=now(),version=version+1 WHERE id=$1", item.ID); e != nil {
			return e
		}
		if e = tx.Commit(ctx); e != nil {
			return e
		}
		respond(w, 201, map[string]string{"id": id, "message": "Evidence submitted privately for independent review."})
		return nil
	}
	return bad(404, "This provider operation is not available.")
}
