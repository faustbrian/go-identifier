package pgxuuid

import (
	"bytes"
	"testing"

	"github.com/faustbrian/go-identifier/v2/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

const canonical = "017f22e2-79b0-7cc3-98c4-dc0c0c07398f"

func TestEncodeWrapSelectsOnlyIdentifierUUIDValues(t *testing.T) {
	if _, next, ok := tryWrapEncodePlan(uuid.ID{1}); !ok || next != (ID{1}) {
		t.Fatalf("encode wrap = %v, %v", next, ok)
	}
	if _, _, ok := tryWrapEncodePlan([16]byte{1}); ok {
		t.Fatal("encode wrap must ignore other [16]byte types")
	}
	if _, _, ok := tryWrapEncodePlan(&uuid.ID{1}); ok {
		t.Fatal("encode wrap must leave pointers to pgx's dereference plan")
	}
}

// The wrapper is what Register adds once v3 drops uuid.ID's own pgx methods.
// Build it by hand so its output is checked independently of which plan pgx
// selects in this version.
func TestEncodePlanWritesBinaryTextAndNull(t *testing.T) {
	original, err := uuid.Parse(canonical)
	if err != nil {
		t.Fatal(err)
	}
	originalBytes := original.Bytes()
	typeMap := pgtype.NewMap()

	for _, test := range []struct {
		name   string
		format int16
		value  uuid.ID
		want   []byte
	}{
		{"binary", pgtype.BinaryFormatCode, original, originalBytes[:]},
		{"text", pgtype.TextFormatCode, original, []byte(canonical)},
		{"binary NULL", pgtype.BinaryFormatCode, uuid.ID{}, nil},
		{"text NULL", pgtype.TextFormatCode, uuid.ID{}, nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			next := typeMap.PlanEncode(pgtype.UUIDOID, test.format, ID{})
			if next == nil {
				t.Fatal("pgx has no UUID encode plan for ID")
			}
			plan := &encodePlan{}
			plan.SetNext(next)

			encoded, err := plan.Encode(test.value, nil)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(encoded, test.want) || (test.want == nil) != (encoded == nil) {
				t.Fatalf("encoding = %q, want %q", encoded, test.want)
			}
		})
	}
}

// go-identifier v2's uuid.ID still implements pgtype.UUIDValuer, so pgx's
// UUIDCodec plans it before any wrap function and Register is a no-op. This
// records that on purpose; it flips when v3 removes the deprecated methods.
func TestRegisterIsNoOpWhileUUIDHasItsOwnPgxMethods(t *testing.T) {
	if _, ok := any(uuid.ID{}).(pgtype.UUIDValuer); !ok {
		t.Skip("uuid.ID no longer implements pgtype.UUIDValuer; Register now wraps it")
	}
	typeMap := pgtype.NewMap()
	Register(typeMap)

	for _, format := range []int16{pgtype.BinaryFormatCode, pgtype.TextFormatCode} {
		plan := typeMap.PlanEncode(pgtype.UUIDOID, format, uuid.ID{})
		if plan == nil {
			t.Fatalf("format %d: no encode plan", format)
		}
		if _, wrapped := plan.(*encodePlan); wrapped {
			t.Fatalf("format %d: Register's wrap plan was selected while uuid.ID implements UUIDValuer", format)
		}
	}
}
