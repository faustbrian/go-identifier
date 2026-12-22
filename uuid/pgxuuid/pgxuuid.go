// Package pgxuuid implements pgx's UUIDScanner and UUIDValuer for
// go-identifier UUIDs. It is a separate module so that importing the uuid
// package does not add pgx to a consumer's module graph.
//
// Code that only passes uuid.ID values or *uuid.ID targets to pgx needs no
// change. In go-identifier v2, pgx reads them through the deprecated
// uuid.ID.ScanUUID; after v3 it reads through uuid.ID.Scan. Both reject an
// unsupported version or variant. Callers of the deprecated ScanUUID and
// UUIDValue methods convert to ID instead.
package pgxuuid

import (
	"github.com/faustbrian/go-identifier/v2/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// ID is a uuid.ID that implements pgx's UUIDScanner and UUIDValuer. Convert
// with ID(value), uuid.ID(value), or (*ID)(&value) to scan in place.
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
