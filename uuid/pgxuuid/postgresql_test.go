package pgxuuid_test

import (
	"bytes"
	"errors"
	"testing"

	identifier "github.com/faustbrian/go-identifier/v3"
	identifierksuid "github.com/faustbrian/go-identifier/v3/ksuid"
	identifiernanoid "github.com/faustbrian/go-identifier/v3/nanoid"
	identifiertypeid "github.com/faustbrian/go-identifier/v3/typeid"
	identifierulid "github.com/faustbrian/go-identifier/v3/ulid"
	identifieruuid "github.com/faustbrian/go-identifier/v3/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// These tests live in this module because they need pgx, which the root
// module no longer requires. They pin how pgx handles the root module's
// identifier types through database/sql's Scanner and Valuer alone.

type uuidTag struct{}

func (uuidTag) Validate(text string) error {
	_, err := identifieruuid.Parse(text)

	return err
}

func TestPostgreSQLNativeUUIDRoundTripsPlainIDInBothFormats(t *testing.T) {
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
			encoded, err := typeMap.Encode(pgtype.UUIDOID, test.format, original, nil)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(encoded, test.want) {
				t.Fatalf("PostgreSQL UUID encoding = %x, want %x", encoded, test.want)
			}

			var decoded identifieruuid.ID
			if err := typeMap.Scan(pgtype.UUIDOID, test.format, encoded, &decoded); err != nil {
				t.Fatal(err)
			}
			if decoded != original {
				t.Fatalf("PostgreSQL UUID round trip = %s", decoded)
			}
		})
	}
}

func TestPostgreSQLNativeUUIDMapsPlainIDZeroToNULL(t *testing.T) {
	typeMap := pgtype.NewMap()

	for _, format := range []int16{pgtype.BinaryFormatCode, pgtype.TextFormatCode} {
		encoded, err := typeMap.Encode(pgtype.UUIDOID, format, identifieruuid.ID{}, nil)
		if err != nil || encoded != nil {
			t.Fatalf("format %d: zero ID encoded as %x, %v; want SQL NULL", format, encoded, err)
		}

		decoded := parsed(t)
		if err := typeMap.Scan(pgtype.UUIDOID, format, nil, &decoded); err != nil || !decoded.IsZero() {
			t.Fatalf("format %d: NULL scanned as %s, %v; want zero ID", format, decoded, err)
		}
	}
}

func TestPostgreSQLNativeUUIDRejectsUnsupportedVersionOrVariantForPlainID(t *testing.T) {
	typeMap := pgtype.NewMap()
	// pgx stores any 128-bit value in a uuid column, so a row can hold bytes
	// this package rejects: version 0 and the NCS variant.
	invalid := [][16]byte{
		{},
		{0x01, 0x7f, 0x22, 0xe2, 0x79, 0xb0, 0x7c, 0xc3, 0x18, 0xc4},
	}

	for _, raw := range invalid {
		for _, test := range []struct {
			name    string
			format  int16
			encoded []byte
		}{
			{"binary", pgtype.BinaryFormatCode, raw[:]},
			{"text", pgtype.TextFormatCode, []byte(pgtype.UUID{Bytes: raw, Valid: true}.String())},
		} {
			t.Run(test.name, func(t *testing.T) {
				original := parsed(t)
				decoded := original
				err := typeMap.Scan(pgtype.UUIDOID, test.format, test.encoded, &decoded)
				if !errors.Is(err, identifier.ErrInvalid) {
					t.Fatalf("Scan(%x) error = %v, want identifier.ErrInvalid", raw, err)
				}
				if decoded != original {
					t.Fatalf("failed Scan replaced the target with %x", decoded.Bytes())
				}
			})
		}
	}
}

func TestPostgreSQLTextStorageRoundTrips(t *testing.T) {
	typeMap := pgtype.NewMap()
	values := []struct {
		name string
		text string
		scan func([]byte) error
	}{
		{
			name: "ULID",
			text: "01ARZ3NDEKTSV4RRFFQ69G5FAV",
			scan: func(encoded []byte) error {
				var value identifierulid.ID
				if err := typeMap.Scan(pgtype.TextOID, pgtype.TextFormatCode, encoded, &value); err != nil {
					return err
				}
				if value.String() != string(encoded) {
					t.Fatalf("ULID changed to %s", value)
				}
				return nil
			},
		},
		{
			name: "TypeID",
			text: "prefix_01h455vb4pex5vsknk084sn02q",
			scan: func(encoded []byte) error {
				var value identifiertypeid.ID
				if err := typeMap.Scan(pgtype.TextOID, pgtype.TextFormatCode, encoded, &value); err != nil {
					return err
				}
				if value.String() != string(encoded) {
					t.Fatalf("TypeID changed to %s", value)
				}
				return nil
			},
		},
		{
			name: "KSUID",
			text: "0ujtsYcgvSTl8PAuAdqWYSMnLOv",
			scan: func(encoded []byte) error {
				var value identifierksuid.ID
				if err := typeMap.Scan(pgtype.TextOID, pgtype.TextFormatCode, encoded, &value); err != nil {
					return err
				}
				if value.String() != string(encoded) {
					t.Fatalf("KSUID changed to %s", value)
				}
				return nil
			},
		},
		{
			name: "NanoID",
			text: "_____________________",
			scan: func(encoded []byte) error {
				var value identifiernanoid.ID
				if err := typeMap.Scan(pgtype.TextOID, pgtype.TextFormatCode, encoded, &value); err != nil {
					return err
				}
				if value.String() != string(encoded) {
					t.Fatalf("NanoID changed to %s", value)
				}
				return nil
			},
		},
	}

	for _, value := range values {
		t.Run(value.name, func(t *testing.T) {
			encoded, err := typeMap.Encode(
				pgtype.TextOID, pgtype.TextFormatCode, value.text, nil,
			)
			if err != nil {
				t.Fatal(err)
			}
			if string(encoded) != value.text {
				t.Fatalf("PostgreSQL text changed to %q", encoded)
			}
			if err := value.scan(encoded); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestPostgreSQLTypedWrapperRoundTrip(t *testing.T) {
	original, err := identifier.Parse[uuidTag](canonical)
	if err != nil {
		t.Fatal(err)
	}

	typeMap := pgtype.NewMap()
	encoded, err := typeMap.Encode(pgtype.TextOID, pgtype.TextFormatCode, original, nil)
	if err != nil {
		t.Fatal(err)
	}
	var decoded identifier.ID[uuidTag]
	if err := typeMap.Scan(pgtype.TextOID, pgtype.TextFormatCode, encoded, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded != original {
		t.Fatalf("PostgreSQL typed wrapper = %s", decoded)
	}
}
