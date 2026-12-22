package pgxuuid_test

import (
	"bytes"
	"database/sql"
	"database/sql/driver"
	"errors"
	"testing"

	identifier "github.com/faustbrian/go-identifier/v2"
	"github.com/faustbrian/go-identifier/v2/uuid"
	"github.com/faustbrian/go-identifier/uuid/pgxuuid/v2"
	"github.com/jackc/pgx/v5/pgtype"
)

const canonical = "017f22e2-79b0-7cc3-98c4-dc0c0c07398f"

var (
	_ pgtype.UUIDScanner = (*pgxuuid.ID)(nil)
	_ pgtype.UUIDValuer  = pgxuuid.ID{}
)

func parsed(t *testing.T) uuid.ID {
	t.Helper()
	id, err := uuid.Parse(canonical)
	if err != nil {
		t.Fatal(err)
	}

	return id
}

// ID has no database/sql methods, so pgx can only reach it through
// UUIDScanner and UUIDValuer; the round trips below exercise those.
func TestIDHasOnlyPgxUUIDMethods(t *testing.T) {
	if _, ok := any(new(pgxuuid.ID)).(sql.Scanner); ok {
		t.Fatal("*ID must not implement sql.Scanner")
	}
	if _, ok := any(pgxuuid.ID{}).(driver.Valuer); ok {
		t.Fatal("ID must not implement driver.Valuer")
	}
}

func TestIDRoundTripsThroughPgxInBothFormats(t *testing.T) {
	original := parsed(t)
	originalBytes := original.Bytes()
	typeMap := pgtype.NewMap()

	for _, test := range []struct {
		name   string
		format int16
		want   []byte
	}{
		{"binary", pgtype.BinaryFormatCode, originalBytes[:]},
		{"text", pgtype.TextFormatCode, []byte(canonical)},
	} {
		t.Run(test.name, func(t *testing.T) {
			encoded, err := typeMap.Encode(pgtype.UUIDOID, test.format, pgxuuid.ID(original), nil)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(encoded, test.want) {
				t.Fatalf("encoding = %q, want %q", encoded, test.want)
			}

			var decoded uuid.ID
			if err := typeMap.Scan(pgtype.UUIDOID, test.format, encoded, (*pgxuuid.ID)(&decoded)); err != nil {
				t.Fatal(err)
			}
			if decoded != original {
				t.Fatalf("round trip = %s, want %s", decoded, original)
			}
		})
	}
}

func TestIDMapsZeroAndNullThroughPgx(t *testing.T) {
	typeMap := pgtype.NewMap()

	encoded, err := typeMap.Encode(pgtype.UUIDOID, pgtype.BinaryFormatCode, pgxuuid.ID{}, nil)
	if err != nil || encoded != nil {
		t.Fatalf("zero encoding = %x, %v; want SQL NULL", encoded, err)
	}

	decoded := parsed(t)
	if err := typeMap.Scan(pgtype.UUIDOID, pgtype.BinaryFormatCode, nil, (*pgxuuid.ID)(&decoded)); err != nil {
		t.Fatal(err)
	}
	if !decoded.IsZero() {
		t.Fatalf("NULL scan = %s, want zero", decoded)
	}
}

func TestIDRejectsUnsupportedVersionThroughPgxWithoutReplacingTarget(t *testing.T) {
	original := parsed(t)
	decoded := original

	err := pgtype.NewMap().Scan(pgtype.UUIDOID, pgtype.BinaryFormatCode, make([]byte, 16), (*pgxuuid.ID)(&decoded))
	if !errors.Is(err, identifier.ErrInvalid) {
		t.Fatalf("invalid UUID scan error = %v", err)
	}
	if decoded != original {
		t.Fatalf("invalid scan replaced target with %s", decoded)
	}
}

func TestIDMethodsMatchTheDeprecatedUUIDMethods(t *testing.T) {
	original := parsed(t)

	value, err := pgxuuid.ID(original).UUIDValue()
	if err != nil || !value.Valid || value.Bytes != original.Bytes() {
		t.Fatalf("UUIDValue = %+v, %v", value, err)
	}
	zeroValue, err := pgxuuid.ID{}.UUIDValue()
	if err != nil || zeroValue.Valid {
		t.Fatalf("zero UUIDValue = %+v, %v", zeroValue, err)
	}

	var scanned uuid.ID
	if err := (*pgxuuid.ID)(&scanned).ScanUUID(value); err != nil || scanned != original {
		t.Fatalf("ScanUUID = %s, %v", scanned, err)
	}
	if err := (*pgxuuid.ID)(&scanned).ScanUUID(pgtype.UUID{Bytes: [16]byte{}, Valid: true}); !errors.Is(err, identifier.ErrInvalid) || scanned != original {
		t.Fatalf("invalid ScanUUID = %s, %v", scanned, err)
	}
	if err := (*pgxuuid.ID)(&scanned).ScanUUID(pgtype.UUID{}); err != nil || !scanned.IsZero() {
		t.Fatalf("NULL ScanUUID = %s, %v", scanned, err)
	}
}
