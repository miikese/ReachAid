package importer

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Preview struct {
	Source     string `json:"source"`
	Rows       int    `json:"rows"`
	New        int    `json:"new"`
	Existing   int    `json:"existing"`
	Duplicates []int  `json:"duplicate_rows"`
	BatchID    string `json:"batch_id,omitempty"`
	Applied    bool   `json:"applied"`
}

func Import(ctx context.Context, db *pgxpool.Pool, records []Facility, source, authorization, actor string, apply bool) (Preview, error) {
	p := Preview{Source: source, Rows: len(records), Duplicates: []int{}}
	if len(source) < 3 || len(source) > 100 || len(authorization) < 15 || len(authorization) > 500 || len(actor) < 3 || len(actor) > 100 {
		return p, fmt.Errorf("source, documented authorization reference and accountable operator are required")
	}
	tx, e := db.Begin(ctx)
	if e != nil {
		return p, e
	}
	defer tx.Rollback(ctx)
	if _, e = tx.Exec(ctx, "SELECT pg_advisory_xact_lock(17290345)"); e != nil {
		return p, e
	}
	type decision struct {
		facility Facility
		skip     bool
	}
	decisions := []decision{}
	for i, f := range records {
		if _, e = tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtext(lower(trim($1))))", f.Name); e != nil {
			return p, e
		}
		var same, duplicate, validState bool
		e = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM organizations WHERE data_source=$1 AND source_record_id=$2),EXISTS(SELECT 1 FROM organizations o WHERE NOT o.is_demo AND (($3<>'' AND o.facility_identifier=$3) OR lower(trim(o.name))=lower($4))),EXISTS(SELECT 1 FROM administrative_areas WHERE country='NG' AND lower(name)=lower($5))`, source, f.SourceRecordID, f.Identifier, f.Name, f.State).Scan(&same, &duplicate, &validState)
		if e != nil {
			return p, e
		}
		if !validState {
			return p, fmt.Errorf("row %d uses an unknown Nigerian state", i+2)
		}
		if same {
			p.Existing++
		} else if duplicate {
			p.Duplicates = append(p.Duplicates, i+2)
		} else {
			p.New++
		}
		decisions = append(decisions, decision{f, same || duplicate})
	}
	if !apply {
		return p, nil
	}
	if len(p.Duplicates) > 0 {
		return p, fmt.Errorf("resolve duplicate rows in dry-run preview before import")
	}
	if p.New == 0 {
		return p, nil
	}
	raw, _ := json.Marshal(records)
	hash := sha256.Sum256(raw)
	if e = tx.QueryRow(ctx, "INSERT INTO import_batches(source,authorization_reference,input_digest,created_by)VALUES($1,$2,$3,$4)RETURNING id::text", source, authorization, hex.EncodeToString(hash[:]), actor).Scan(&p.BatchID); e != nil {
		return p, e
	}
	for _, d := range decisions {
		if d.skip {
			continue
		}
		f := d.facility
		var org string
		if e = tx.QueryRow(ctx, "INSERT INTO organizations(name,description,website,facility_identifier,facility_category,ownership_type,data_source,source_record_id,import_batch_id)VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)RETURNING id::text", f.Name, f.Description, f.Website, f.Identifier, f.Category, f.Ownership, source, f.SourceRecordID, p.BatchID).Scan(&org); e != nil {
			return p, e
		}
		if _, e = tx.Exec(ctx, `INSERT INTO services(organization_id,name,description,category,country,state,lga,city,public_address,phone,website,source_category)VALUES($1,$2,$3,'healthcare','NG',$4,$5,$6,$7,$8,$9,$10)`, org, f.Name, f.Description, f.State, f.LGA, f.City, f.Address, f.Phone, f.Website, source); e != nil {
			return p, e
		}
	}
	if _, e = tx.Exec(ctx, "INSERT INTO audit_logs(action,resource_id,reason)VALUES('import.created',$1,$2)", p.BatchID, "Authorized draft import by "+actor+"; source="+source+"; no verification or publication granted"); e != nil {
		return p, e
	}
	if e = tx.Commit(ctx); e != nil {
		return p, e
	}
	p.Applied = true
	return p, nil
}
func Reverse(ctx context.Context, db *pgxpool.Pool, batch, actor string) error {
	if len(batch) != 36 || len(actor) < 3 || len(actor) > 100 {
		return fmt.Errorf("valid batch ID and accountable operator are required")
	}
	tx, e := db.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	if _, e = tx.Exec(ctx, "SELECT pg_advisory_xact_lock(17290345)"); e != nil {
		return e
	}
	var reversed bool
	if e = tx.QueryRow(ctx, "SELECT reversed_at IS NOT NULL FROM import_batches WHERE id=$1 FOR UPDATE", batch).Scan(&reversed); e != nil {
		return fmt.Errorf("import batch not found")
	}
	if reversed {
		return nil
	}
	rows, e := tx.Query(ctx, "SELECT id FROM organizations WHERE import_batch_id=$1 ORDER BY id FOR UPDATE", batch)
	if e != nil {
		return e
	}
	for rows.Next() {
	}
	rows.Close()
	if rows.Err() != nil {
		return rows.Err()
	}
	var active bool
	e = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM services s JOIN organizations o ON o.id=s.organization_id WHERE o.import_batch_id=$1 AND (s.publication_status<>'draft' OR s.trust_status<>'unverified')) OR EXISTS(SELECT 1 FROM organization_memberships m JOIN organizations o ON o.id=m.organization_id WHERE o.import_batch_id=$1) OR EXISTS(SELECT 1 FROM organization_claims c JOIN organizations o ON o.id=c.organization_id WHERE o.import_batch_id=$1) OR EXISTS(SELECT 1 FROM verification_requests v JOIN organizations o ON o.id=v.organization_id WHERE o.import_batch_id=$1)`, batch).Scan(&active)
	if e != nil {
		return e
	}
	if active {
		return fmt.Errorf("batch has entered onboarding or review; use a reviewed correction instead of reversal")
	}
	if _, e = tx.Exec(ctx, "UPDATE services SET publication_status='suspended',trust_status='suspended',version=version+1 WHERE organization_id IN(SELECT id FROM organizations WHERE import_batch_id=$1)", batch); e != nil {
		return e
	}
	if _, e = tx.Exec(ctx, "UPDATE organizations SET publication_status='suspended' WHERE import_batch_id=$1", batch); e != nil {
		return e
	}
	if _, e = tx.Exec(ctx, "UPDATE import_batches SET reversed_at=now() WHERE id=$1", batch); e != nil {
		return e
	}
	if _, e = tx.Exec(ctx, "INSERT INTO audit_logs(action,resource_id,reason)VALUES('import.reversed',$1,$2)", batch, "Unpublished draft batch suspended by "+strings.TrimSpace(actor)); e != nil {
		return e
	}
	return tx.Commit(ctx)
}
