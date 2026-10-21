package platform

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5"

	"github.com/jackc/pgx/v5/pgxpool"
	"reachaid/api/internal/auth"
)

// BootstrapOperator is an operator-only command; credentials never enter source
// files or a public setup endpoint. Re-running it preserves an existing password.
func BootstrapOperator(ctx context.Context, db *pgxpool.Pool, address, password string, temporary bool) (bool, error) {
	em, valid := email(address)
	minimum := 16
	if temporary {
		minimum = 8
	}
	if !valid || len(password) < minimum || len(password) > 128 {
		return false, fmt.Errorf("provide a valid OPERATOR_EMAIL and an OPERATOR_PASSWORD of %d–128 characters; short initial credentials require OPERATOR_TEMPORARY_PASSWORD=true", minimum)
	}
	tx, e := db.Begin(ctx)
	if e != nil {
		return false, e
	}
	defer tx.Rollback(ctx)
	if _, e = tx.Exec(ctx, "SELECT pg_advisory_xact_lock(17290345)"); e != nil {
		return false, e
	}
	var existingID, existingRole string
	e = tx.QueryRow(ctx, "SELECT id::text,role FROM users WHERE email=$1", em).Scan(&existingID, &existingRole)
	if e == nil {
		if existingRole != "super_admin" {
			return false, fmt.Errorf("existing account must use the reviewed staff appointment workflow; bootstrap cannot elevate its role")
		}
		return false, nil
	}
	if e != pgx.ErrNoRows {
		return false, e
	}
	var provisioned bool
	if e = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM users WHERE role='super_admin')").Scan(&provisioned); e != nil {
		return false, e
	}
	if provisioned {
		return false, fmt.Errorf("an owner is already provisioned; use the reviewed super-administrator appointment workflow")
	}
	var id string
	var created bool
	e = tx.QueryRow(ctx, `INSERT INTO users(email,name,password_hash,role,email_verified,password_change_required)
		VALUES($1,'ReachAid operator',$2,'super_admin',true,$3)
		RETURNING id::text,(xmax=0)`, em, auth.Hash(password), temporary).Scan(&id, &created)
	if e != nil {
		return false, e
	}
	if _, e = tx.Exec(ctx, "INSERT INTO audit_logs(actor,action,resource_id,reason)VALUES($1,'operator.bootstrap',$1,'Explicit operator command; existing credentials preserved')", id); e != nil {
		return false, e
	}
	return created, tx.Commit(ctx)
}
