// Package pgxuuid connects go-identifier UUIDs to pgx's native PostgreSQL UUID
// codec. It is a separate module so that importing the uuid package does not
// add pgx to a consumer's module graph.
//
// Call Register on a connection's type map, for example from
// pgxpool.Config.AfterConnect, to encode uuid.ID values and scan into *uuid.ID
// targets through pgx's binary UUID format. Without Register, pgx still reads
// and writes uuid.ID through its database/sql Scan and Value methods.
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

// Register makes typeMap encode uuid.ID values and scan into *uuid.ID targets
// through ID. It prepends its plans, so call it once per type map before the
// map is shared between goroutines.
func Register(typeMap *pgtype.Map) {
	typeMap.TryWrapEncodePlanFuncs = append(
		[]pgtype.TryWrapEncodePlanFunc{tryWrapEncodePlan},
		typeMap.TryWrapEncodePlanFuncs...,
	)
	typeMap.TryWrapScanPlanFuncs = append(
		[]pgtype.TryWrapScanPlanFunc{tryWrapScanPlan},
		typeMap.TryWrapScanPlanFuncs...,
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

func tryWrapScanPlan(target any) (pgtype.WrappedScanPlanNextSetter, any, bool) {
	if id, ok := target.(*uuid.ID); ok {
		return &scanPlan{}, (*ID)(id), true
	}

	return nil, nil, false
}

type scanPlan struct {
	next pgtype.ScanPlan
}

func (plan *scanPlan) SetNext(next pgtype.ScanPlan) { plan.next = next }

func (plan *scanPlan) Scan(src []byte, target any) error {
	return plan.next.Scan(src, (*ID)(target.(*uuid.ID)))
}
