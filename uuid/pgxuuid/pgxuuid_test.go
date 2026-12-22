package pgxuuid_test

import (
	"errors"
	"testing"

	identifier "github.com/faustbrian/go-identifier/v2"
	"github.com/faustbrian/go-identifier/v2/uuid"
	"github.com/faustbrian/go-identifier/uuid/pgxuuid/v2"
	"github.com/jackc/pgx/v5/pgtype"
)

const canonical = "017f22e2-79b0-7cc3-98c4-dc0c0c07398f"

func TestScanIntoIdentifierUUIDRejectsUnsupportedVersionWithoutReplacingTarget(t *testing.T) {
	original, err := uuid.Parse(canonical)
	if err != nil {
		t.Fatal(err)
	}
	decoded := original
	typeMap := pgtype.NewMap()
	pgxuuid.Register(typeMap)

	err = typeMap.Scan(pgtype.UUIDOID, pgtype.BinaryFormatCode, make([]byte, 16), &decoded)
	if !errors.Is(err, identifier.ErrInvalid) {
		t.Fatalf("invalid UUID scan error = %v", err)
	}
	if decoded != original {
		t.Fatalf("invalid scan replaced target with %s", decoded)
	}
}

func TestIDImplementsPgxUUIDInterfaces(t *testing.T) {
	original, err := uuid.Parse(canonical)
	if err != nil {
		t.Fatal(err)
	}

	var scanner pgtype.UUIDScanner = new(pgxuuid.ID)
	if err := scanner.ScanUUID(pgtype.UUID{Bytes: original.Bytes(), Valid: true}); err != nil {
		t.Fatal(err)
	}
	if got := uuid.ID(*scanner.(*pgxuuid.ID)); got != original {
		t.Fatalf("ScanUUID = %s", got)
	}

	var valuer pgtype.UUIDValuer = pgxuuid.ID(original)
	value, err := valuer.UUIDValue()
	if err != nil || !value.Valid || value.Bytes != original.Bytes() {
		t.Fatalf("UUIDValue = %+v, %v", value, err)
	}
}

func TestIDMapsZeroAndNullAndRejectsInvalidBytes(t *testing.T) {
	value, err := pgxuuid.ID{}.UUIDValue()
	if err != nil || value.Valid {
		t.Fatalf("zero UUIDValue = %+v, %v", value, err)
	}

	original, err := uuid.Parse(canonical)
	if err != nil {
		t.Fatal(err)
	}
	id := pgxuuid.ID(original)
	if err := id.ScanUUID(pgtype.UUID{Bytes: [16]byte{}, Valid: true}); !errors.Is(err, identifier.ErrInvalid) {
		t.Fatalf("invalid ScanUUID error = %v", err)
	}
	if uuid.ID(id) != original {
		t.Fatal("invalid ScanUUID replaced the receiver")
	}
	if err := id.ScanUUID(pgtype.UUID{}); err != nil || !uuid.ID(id).IsZero() {
		t.Fatalf("NULL ScanUUID = %s, %v", uuid.ID(id), err)
	}
}
