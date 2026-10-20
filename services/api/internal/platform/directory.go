package platform

import (
	"encoding/json"
	"github.com/jackc/pgx/v5"
	"math"
	"net/http"
	"reachaid/api/internal/directory"
	reportpolicy "reachaid/api/internal/reports"
	"strconv"
	"strings"
	"time"
)

const publicSelect = `SELECT jsonb_build_object('id',s.id,'organization_id',o.id,'organization',o.name,'name',s.name,'description',s.description,'category',s.category,'country',s.country,'state',s.state,'city',s.city,'public_address',s.public_address,'website',s.website,'phone',s.phone,'eligibility',s.eligibility,'cost',s.cost,'fee_information',s.fee_information,'accessibility',s.accessibility,'hours',s.hours,'time_zone',s.time_zone,'languages',s.languages,'trust_status',s.trust_status,'source_category',s.source_category,'source_url',s.source_url,'last_verified_at',s.last_verified_at,'last_availability_at',s.last_availability_at,'review_due_at',s.review_due_at,'updated_at',s.updated_at,'latitude',ST_Y(s.location::geometry),'longitude',ST_X(s.location::geometry),'is_demo',s.is_demo,'service_status',s.service_status,'version',s.version,'field_confirmations',coalesce((SELECT jsonb_object_agg(f.field,jsonb_build_object('confirmed_at',f.confirmed_at,'expires_at',f.expires_at)) FROM field_confirmations f WHERE f.service_id=s.id),'{}'::jsonb)) FROM services s JOIN organizations o ON o.id=s.organization_id`

func (s *Server) publicWhere() string {
	return `s.publication_status='published' AND o.publication_status='published' AND s.trust_status NOT IN('suspended','disputed') AND s.is_demo=$1`
}
func (s *Server) readServices(r *http.Request, sql string, args ...any) ([]directory.Service, error) {
	rows, e := s.DB.Query(r.Context(), sql, args...)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []directory.Service{}
	for rows.Next() {
		var raw []byte
		var item directory.Service
		if e = rows.Scan(&raw); e != nil {
			return nil, e
		}
		if e = json.Unmarshal(raw, &item); e != nil {
			return nil, e
		}
		item.Enrich(time.Now())
		out = append(out, item)
	}
	return out, rows.Err()
}
func (s *Server) getService(r *http.Request, id string, private bool) (directory.Service, error) {
	if !UUID(id) {
		return directory.Service{}, bad(404, "Service not found.")
	}
	where := s.publicWhere()
	if private {
		where = "s.is_demo=$1"
	}
	items, e := s.readServices(r, publicSelect+" WHERE "+where+" AND s.id=$2", s.Config.Demo, id)
	if e != nil {
		return directory.Service{}, e
	}
	if len(items) == 0 {
		return directory.Service{}, bad(404, "Service not found.")
	}
	return items[0], nil
}
func rawRows(w http.ResponseWriter, rows pgx.Rows, key string) error {
	defer rows.Close()
	items := []json.RawMessage{}
	for rows.Next() {
		var raw []byte
		if e := rows.Scan(&raw); e != nil {
			return e
		}
		items = append(items, raw)
	}
	if e := rows.Err(); e != nil {
		return e
	}
	respond(w, 200, map[string]any{key: items})
	return nil
}
func (s *Server) directory(w http.ResponseWriter, r *http.Request, path string) error {
	if r.Method != "GET" {
		return bad(405, "This resource is read-only.")
	}
	ctx := r.Context()
	queries := map[string]string{"categories": "SELECT to_jsonb(c) FROM categories c ORDER BY name", "countries": "SELECT to_jsonb(c) FROM countries c ORDER BY name", "administrative-areas": "SELECT to_jsonb(a) FROM administrative_areas a ORDER BY name"}
	if q, ok := queries[path]; ok {
		rows, e := s.DB.Query(ctx, q)
		if e != nil {
			return e
		}
		return rawRows(w, rows, "items")
	}
	if path == "organizations" {
		rows, e := s.DB.Query(ctx, "SELECT jsonb_build_object('id',o.id,'name',o.name,'description',o.description,'website',o.website) FROM organizations o WHERE o.publication_status='published' AND EXISTS(SELECT 1 FROM services s WHERE s.organization_id=o.id AND s.publication_status='published' AND s.is_demo=$1 AND s.trust_status NOT IN('suspended','disputed')) ORDER BY name LIMIT 100", s.Config.Demo)
		if e != nil {
			return e
		}
		return rawRows(w, rows, "items")
	}
	if strings.HasPrefix(path, "services/") {
		item, e := s.getService(r, strings.TrimPrefix(path, "services/"), false)
		if e != nil {
			return e
		}
		respond(w, 200, item)
		return nil
	}
	if path != "services" && path != "search/services" {
		return bad(404, "Resource not found.")
	}
	q := r.URL.Query()
	term := strings.TrimSpace(q.Get("q"))
	if len(term) > 150 {
		return bad(400, "Search terms must be 150 characters or fewer.")
	}
	limit := 12
	offset := 0
	var e error
	if q.Has("limit") {
		limit, e = strconv.Atoi(q.Get("limit"))
		if e != nil || limit < 1 || limit > 50 {
			return bad(400, "Limit must be between 1 and 50.")
		}
	}
	if q.Has("offset") {
		offset, e = strconv.Atoi(q.Get("offset"))
		if e != nil || offset < 0 || offset > 10000 {
			return bad(400, "Invalid page offset.")
		}
	}
	lat, lng, radius := 0.0, 0.0, 0.0
	if q.Has("lat") || q.Has("lng") || q.Has("radius_km") {
		lat, e = strconv.ParseFloat(q.Get("lat"), 64)
		if e != nil || math.IsNaN(lat) || math.Abs(lat) > 90 {
			return bad(400, "Invalid latitude.")
		}
		lng, e = strconv.ParseFloat(q.Get("lng"), 64)
		if e != nil || math.IsNaN(lng) || math.Abs(lng) > 180 {
			return bad(400, "Invalid longitude.")
		}
		radius, e = strconv.ParseFloat(q.Get("radius_km"), 64)
		if e != nil || math.IsNaN(radius) || radius <= 0 || radius > 500 {
			return bad(400, "Radius must be between 0 and 500 km.")
		}
	}
	trust := q.Get("trust")
	if trust != "" && trust != "verified" && trust != "unverified" && trust != "needs-reconfirmation" && trust != "under-review" && trust != "disputed" {
		return bad(400, "Invalid verification filter.")
	}
	where := s.publicWhere() + ` AND ($2='' OR s.name ILIKE '%'||$2||'%' OR s.description ILIKE '%'||$2||'%' OR s.city ILIKE '%'||$2||'%') AND ($3='' OR s.category=$3 OR s.category IN(SELECT id FROM categories WHERE parent_id=$3)) AND ($4='' OR s.country=$4) AND ($5='' OR lower(s.state)=lower($5)) AND ($6='' OR s.city ILIKE '%'||$6||'%') AND ($7='' OR CASE WHEN s.trust_status='verified' AND (s.review_due_at<=now() OR s.review_due_at IS NULL) THEN 'needs-reconfirmation' ELSE s.trust_status END=$7) AND ($8='' OR (s.cost=$8 AND (s.is_demo OR EXISTS(SELECT 1 FROM field_confirmations f WHERE f.service_id=s.id AND f.field='fees' AND f.expires_at>now())))) AND ($9='' OR $9=ANY(s.accessibility)) AND ($10::double precision=0 OR ST_DWithin(s.location,ST_SetSRID(ST_MakePoint($12,$11),4326)::geography,$10*1000))`
	args := []any{s.Config.Demo, term, q.Get("category"), q.Get("country"), q.Get("state"), q.Get("city"), trust, q.Get("cost"), q.Get("accessibility"), radius, lat, lng}
	if q.Get("open_now") == "true" {
		where += ` AND (s.is_demo OR EXISTS(SELECT 1 FROM field_confirmations f WHERE f.service_id=s.id AND f.field='hours' AND f.expires_at>now())) AND s.hours->>lower(trim(to_char(now() AT TIME ZONE s.time_zone,'Day'))) ~ '^\d{2}:\d{2}-\d{2}:\d{2}$' AND to_char(now() AT TIME ZONE s.time_zone,'HH24:MI') >= split_part(s.hours->>lower(trim(to_char(now() AT TIME ZONE s.time_zone,'Day'))),'-',1) AND to_char(now() AT TIME ZONE s.time_zone,'HH24:MI') < split_part(s.hours->>lower(trim(to_char(now() AT TIME ZONE s.time_zone,'Day'))),'-',2)`
	}
	var total int
	if e = s.DB.QueryRow(ctx, "SELECT count(*) FROM services s JOIN organizations o ON o.id=s.organization_id WHERE "+where, args...).Scan(&total); e != nil {
		return e
	}
	args = append(args, limit, offset)
	items, e := s.readServices(r, publicSelect+" WHERE "+where+` ORDER BY (lower(s.name)=lower($2)) DESC,(s.trust_status='verified' AND s.review_due_at>now()) DESC,s.updated_at DESC,s.id LIMIT $13 OFFSET $14`, args...)
	if e != nil {
		return e
	}
	for i := range items {
		items[i].MatchReasons = []string{"Matches your selected filters"}
		if term != "" {
			items[i].MatchReasons = append(items[i].MatchReasons, "Name, description or city matches your search")
		}
		if items[i].TrustStatus == "verified" {
			items[i].MatchReasons = append(items[i].MatchReasons, "Verification is within its review period")
		}
	}
	respond(w, 200, map[string]any{"items": items, "total": total, "limit": limit, "offset": offset, "demo_mode": s.Config.Demo, "ranking": "Exact name match first, then current verification, then most recently updated. No sponsored ranking."})
	return nil
}
func (s *Server) report(w http.ResponseWriter, r *http.Request) error {
	if e := s.limit(r, "reports", 5, time.Hour); e != nil {
		return e
	}
	var d struct {
		ServiceID                      string `json:"service_id"`
		Category, Description, Website string
	}
	if e := readJSON(w, r, &d); e != nil {
		return e
	}
	if d.Website != "" {
		return bad(400, "Unable to accept this report.")
	}
	if !reportpolicy.Categories[d.Category] || len([]rune(d.Description)) > 1000 {
		return bad(400, "Choose a report category and use 1,000 characters or fewer.")
	}
	if _, e := s.getService(r, d.ServiceID, false); e != nil {
		return e
	}
	var user any
	if u, e := s.user(r); e == nil {
		if r.Header.Get("X-CSRF-Token") != u.CSRF {
			return bad(403, "Refresh before submitting your report.")
		}
		user = u.ID
	}
	key := digest(d.ServiceID + d.Category + strings.ToLower(strings.TrimSpace(d.Description)))
	tx, e := s.DB.Begin(r.Context())
	if e != nil {
		return e
	}
	defer tx.Rollback(r.Context())
	if _, e = tx.Exec(r.Context(), "SELECT pg_advisory_xact_lock(hashtext($1))", key); e != nil {
		return e
	}
	var exists bool
	if e = tx.QueryRow(r.Context(), "SELECT EXISTS(SELECT 1 FROM listing_reports WHERE dedup_key=$1 AND created_at>now()-interval '24 hours')", key).Scan(&exists); e != nil {
		return e
	}
	if exists {
		respond(w, 202, map[string]string{"message": "A matching report is already in the review queue. Thank you for helping keep information accurate."})
		return nil
	}
	var id string
	e = tx.QueryRow(r.Context(), "INSERT INTO listing_reports(service_id,user_id,category,description,dedup_key)VALUES($1,$2,$3,$4,$5)RETURNING id::text", d.ServiceID, user, d.Category, strings.TrimSpace(d.Description), key).Scan(&id)
	if e != nil {
		return e
	}
	if e = tx.Commit(r.Context()); e != nil {
		return e
	}
	respond(w, 202, map[string]string{"id": id, "message": "Your report has been received for review. It has not changed the public listing."})
	return nil
}
