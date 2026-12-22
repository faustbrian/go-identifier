// Package pgxuuid connects go-identifier UUIDs to pgx's native PostgreSQL UUID
// codec. It is a separate module so that importing the uuid package does not
// add pgx to a consumer's module graph.
//
// Convert a uuid.ID to ID to use pgx's UUIDScanner and UUIDValuer directly.
// Register optionally makes a pgx type map encode uuid.ID query arguments
// through ID. Reads into *uuid.ID always go through uuid.ID.Scan, because pgx
// prefers a target's sql.Scanner over wrapped scan plans. Scan rejects an
// unsupported version or variant just as ID.ScanUUID does.
package pgxuuid

import (
	"github.com/faustbrian/go-identifier/v2/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// ID is a uuid.ID that implements pgx's UUIDScanner and UUIDValuer. Convert
// with ID(value) and uuid.ID(value); both are copies.
type ID uuid.ID

// ScanUUID clears id for a pgx NULL; otherwise it validates and copies bytes.
// Invalid version or variant wraps identifier.ErrInvalid without replacing id.
func (id *ID) ScanUUID(value pgtype.UUID) error {
	if !value.Valid {
		*id = ID{}

		return nil
	}

	parsed, err := uuid.FromBytes(value.Bytes)
	if err != nil {
		return err
	}
	*id = ID(parsed)

	return nil
}

// UUIDValue returns copied bytes for pgx, or an invalid pgtype.UUID (SQL NULL)
// when unassigned. It does not revalidate a caller-mutated array.
func (id ID) UUIDValue() (pgtype.UUID, error) {
	value := uuid.ID(id)
	if value.IsZero() {
		return pgtype.UUID{}, nil
	}

	return pgtype.UUID{Bytes: value.Bytes(), Valid: true}, nil
}

// Register makes typeMap encode uuid.ID values through ID, keeping pgx's
// 16-byte binary UUID format and SQL NULL for an unassigned ID. It only affects
// encoding; reads always use uuid.ID.Scan.
//
// While the go-identifier v2 uuid.ID still has its deprecated ScanUUID and
// UUIDValue methods, pgx selects those first and Register has no effect. Once
// v3 removes them, Register keeps binary encoding instead of pgx falling back to
// the canonical text that uuid.ID.Value returns. Calling it is optional, for
// example from pgxpool.Config.AfterConnect.
//
// Call Register once per type map before first use. It prepends a wrap plan but
// does not clear plans the map has already memoized for uuid.ID.
func Register(typeMap *pgtype.Map) {
	typeMap.TryWrapEncodePlanFuncs = append(
		[]pgtype.TryWrapEncodePlanFunc{tryWrapEncodePlan},
		typeMap.TryWrapEncodePlanFuncs...,
	)
}

func tryWrapEncodePlan(value any) (pgtype.WrappedEncodePlanNextSetter, any, bool) {
	if id, ok := value.(uuid.ID); ok {
		return &encodePlan{}, ID(id), true
	}

	return nil, nil, false
}

type encodePlan struct {
	next pgtype.EncodePlan
}

func (plan *encodePlan) SetNext(next pgtype.EncodePlan) { plan.next = next }

func (plan *encodePlan) Encode(value any, buf []byte) ([]byte, error) {
	return plan.next.Encode(ID(value.(uuid.ID)), buf)
}
