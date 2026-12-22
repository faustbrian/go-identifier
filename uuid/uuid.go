// Package uuid implements the RFC 9562 UUID profile with strict lowercase
// parsing and explicitly owned UUIDv4 and monotonic UUIDv7 generation.
// Start with Parse, NewV4Generator, or NewV7Generator. SQL and pgx UUID codecs
// require no running database; the package introduces no cgo or background work.
// Native pgx UUID support lives in the separate
// github.com/faustbrian/go-identifier/uuid/pgxuuid/v2 module.
//
// UUIDs are public identifiers, not credentials. Time-bearing UUIDs expose
// timestamps, and per-generator monotonicity is not distributed uniqueness.
// Strict text and generation policies are recorded as IDENTIFIER-UUID-DEC-001
// and IDENTIFIER-UUID-DEC-002 in docs/specification-decisions.md.
package uuid

import (
	"bytes"
	cryptorand "crypto/rand"
	"database/sql/driver"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"sync"
	"time"

	identifier "github.com/faustbrian/go-identifier/v2"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	gregorianToUnixSeconds = int64(12_219_292_800)
	maximumUnixMillis      = int64(281_474_976_710_655)
	textLength             = 36
	maximumJSONBytes       = textLength*6 + 2
)

// ID is a UUID value copied by assignment. Callers can mutate their own array
// value; outbound encoding assumes it remains an assigned, valid UUID. Bytes
// returns a copy rather than an alias.
// Read-only methods may run concurrently if the array is not mutated. Decode
// methods require a non-nil receiver and exclusive access. The zero ID is
// unassigned; String formats its bits, but text/binary marshaling rejects it.
type ID [16]byte

// Parse accepts only canonical lowercase RFC 9562 text and versions 1 through
// 8 using the RFC variant. Nil/Max UUIDs, uppercase and alternate wrappers are
// deliberately outside this profile (IDENTIFIER-UUID-DEC-001; protected by
// TestParseRejectsNonCanonicalAndInvalidUUIDs). Failure returns a zero ID and
// an error wrapping identifier.ErrInvalid.
func Parse(text string) (ID, error) {
	if len(text) != textLength || text[8] != '-' || text[13] != '-' || text[18] != '-' || text[23] != '-' {
		return ID{}, fmt.Errorf("%w: UUID must use canonical 8-4-4-4-12 form", identifier.ErrInvalid)
	}

	var compact [32]byte
	index := 0
	for position := range len(text) {
		if position == 8 || position == 13 || position == 18 || position == 23 {
			continue
		}
		character := text[position]
		if !isLowerHex(character) {
			return ID{}, fmt.Errorf("%w: UUID contains non-canonical hexadecimal", identifier.ErrInvalid)
		}
		compact[index] = character
		index++
	}

	var id ID
	_, _ = hex.Decode(id[:], compact[:])

	return validate(id)
}

// FromBytes copies and validates version 1 through 8 and the RFC variant.
// Invalid bytes return the zero ID and an error wrapping identifier.ErrInvalid.
func FromBytes(value [16]byte) (ID, error) { return validate(ID(value)) }

func validate(id ID) (ID, error) {
	version := id.Version()
	if version < 1 || version > 8 {
		return ID{}, fmt.Errorf("%w: UUID version is unsupported", identifier.ErrInvalid)
	}
	if id[8]&0xc0 != 0x80 {
		return ID{}, fmt.Errorf("%w: UUID is not the RFC variant", identifier.ErrInvalid)
	}

	return id, nil
}

func isLowerHex(character byte) bool {
	return character >= '0' && character <= '9' || character >= 'a' && character <= 'f'
}

// Bytes returns a copy of the 16-byte UUID.
func (id ID) Bytes() [16]byte { return [16]byte(id) }

// IsZero reports whether no UUID has been assigned.
func (id ID) IsZero() bool { return id == ID{} }

// Version returns the RFC version nibble.
func (id ID) Version() int { return int(id[6] >> 4) }

// Compare returns -1, 0, or 1 according to unsigned binary ordering.
func (id ID) Compare(other ID) int { return bytes.Compare(id[:], other[:]) }

// String returns canonical lowercase text.
func (id ID) String() string {
	var text [textLength]byte
	hex.Encode(text[0:8], id[0:4])
	text[8] = '-'
	hex.Encode(text[9:13], id[4:6])
	text[13] = '-'
	hex.Encode(text[14:18], id[6:8])
	text[18] = '-'
	hex.Encode(text[19:23], id[8:10])
	text[23] = '-'
	hex.Encode(text[24:36], id[10:16])

	return string(text[:])
}

// LogValue redacts the UUID from structured logs.
func (id ID) LogValue() slog.Value { return slog.StringValue("[REDACTED]") }

// Inspect extracts UTC timestamps for versions 1, 6, and 7 only. Sortable is
// true for versions 6 and 7; it does not establish generation order or validity
// for a caller-mutated array.
func (id ID) Inspect() identifier.Inspection {
	inspection := identifier.Inspection{Family: identifier.FamilyUUID, Version: id.Version()}

	switch id.Version() {
	case 1:
		low := uint64(binary.BigEndian.Uint32(id[0:4]))
		middle := uint64(binary.BigEndian.Uint16(id[4:6])) << 32
		high := uint64(binary.BigEndian.Uint16(id[6:8])&0x0fff) << 48
		inspection.Timestamp = gregorianTime(high | middle | low)
		inspection.HasTime = true
	case 6:
		high := uint64(binary.BigEndian.Uint32(id[0:4])) << 28
		middle := uint64(binary.BigEndian.Uint16(id[4:6])) << 12
		low := uint64(binary.BigEndian.Uint16(id[6:8]) & 0x0fff)
		inspection.Timestamp = gregorianTime(high | middle | low)
		inspection.HasTime = true
		inspection.Sortable = true
	case 7:
		milliseconds := int64(id[0])<<40 | int64(id[1])<<32 | int64(id[2])<<24 |
			int64(id[3])<<16 | int64(id[4])<<8 | int64(id[5])
		inspection.Timestamp = time.UnixMilli(milliseconds).UTC()
		inspection.HasTime = true
		inspection.Sortable = true
	}

	return inspection
}

func gregorianTime(ticks uint64) time.Time {
	// #nosec G115 -- an RFC UUID timestamp is 60 bits, so seconds fit int64.
	seconds := int64(ticks/10_000_000) - gregorianToUnixSeconds
	nanoseconds := int64(ticks%10_000_000) * 100

	return time.Unix(seconds, nanoseconds).UTC()
}

// MarshalText returns newly allocated canonical text, or identifier.ErrInvalid
// when unassigned.
func (id ID) MarshalText() ([]byte, error) {
	if id.IsZero() {
		return nil, fmt.Errorf("%w: zero UUID", identifier.ErrInvalid)
	}

	return []byte(id.String()), nil
}

// UnmarshalText parses text and replaces id only on success. Invalid input
// wraps identifier.ErrInvalid; input bytes are not retained.
func (id *ID) UnmarshalText(text []byte) error {
	if len(text) != textLength {
		return fmt.Errorf("%w: UUID text length is invalid", identifier.ErrInvalid)
	}

	parsed, err := Parse(string(text))
	if err != nil {
		return err
	}
	*id = parsed

	return nil
}

// MarshalBinary returns a new 16-byte representation, or identifier.ErrInvalid
// when unassigned.
func (id ID) MarshalBinary() ([]byte, error) {
	if id.IsZero() {
		return nil, fmt.Errorf("%w: zero UUID", identifier.ErrInvalid)
	}

	result := make([]byte, len(id))
	copy(result, id[:])

	return result, nil
}

// UnmarshalBinary requires exactly 16 bytes and copies them on success.
// Invalid input wraps identifier.ErrInvalid and leaves id unchanged.
// UUID version and variant are validated by FromBytes.
func (id *ID) UnmarshalBinary(data []byte) error {
	if len(data) != 16 {
		return fmt.Errorf("%w: UUID binary length is invalid", identifier.ErrInvalid)
	}

	var value [16]byte
	copy(value[:], data)
	parsed, err := FromBytes(value)
	if err != nil {
		return err
	}
	*id = parsed

	return nil
}

// MarshalJSON encodes a UUID as a JSON string or an unassigned value as null.
func (id ID) MarshalJSON() ([]byte, error) {
	if id.IsZero() {
		return []byte("null"), nil
	}

	return json.Marshal(id.String())
}

// UnmarshalJSON parses a bounded JSON string, or clears id for the exact token
// null. Invalid input wraps identifier.ErrInvalid and leaves id unchanged.
// Encoded input is limited to 218 bytes, including quotes and escapes.
func (id *ID) UnmarshalJSON(data []byte) error {
	if bytes.Equal(data, []byte("null")) {
		*id = ID{}

		return nil
	}
	if len(data) > maximumJSONBytes {
		return fmt.Errorf("%w: UUID JSON length is invalid", identifier.ErrInvalid)
	}

	var text string
	if err := json.Unmarshal(data, &text); err != nil {
		return fmt.Errorf("%w: malformed UUID JSON", identifier.ErrInvalid)
	}

	parsed, err := Parse(text)
	if err != nil {
		return err
	}
	*id = parsed

	return nil
}

// Value returns canonical text for database/sql, or nil (SQL NULL) when unassigned.
func (id ID) Value() (driver.Value, error) {
	if id.IsZero() {
		return nil, nil
	}

	return id.String(), nil
}

// Scan accepts canonical strings, byte slices, or nil (SQL NULL). A 16-byte
// slice is interpreted as binary; other slices are text. Invalid input wraps
// identifier.ErrInvalid and leaves id unchanged; nil clears id. Bytes are copied.
func (id *ID) Scan(src any) error {
	switch value := src.(type) {
	case nil:
		*id = ID{}

		return nil
	case string:
		parsed, err := Parse(value)
		if err != nil {
			return err
		}
		*id = parsed

		return nil
	case []byte:
		if len(value) == 16 {
			return id.UnmarshalBinary(value)
		}

		return id.UnmarshalText(value)
	default:
		return fmt.Errorf("%w: unsupported UUID scan source", identifier.ErrInvalid)
	}
}

// ScanUUID clears id for a pgx NULL; otherwise it validates and copies bytes.
// Invalid version/variant wraps identifier.ErrInvalid without replacing id.
//
// Deprecated: Its pgtype signature keeps pgx in the module graph of every uuid
// consumer, and v3 removes it. Code that only passes *ID to pgx needs no
// change, because pgx then scans through Scan. Direct callers import
// github.com/faustbrian/go-identifier/uuid/pgxuuid/v2 and call
// (*pgxuuid.ID)(&id).ScanUUID(value) instead.
func (id *ID) ScanUUID(value pgtype.UUID) error {
	if !value.Valid {
		*id = ID{}

		return nil
	}

	parsed, err := FromBytes(value.Bytes)
	if err != nil {
		return err
	}
	*id = parsed

	return nil
}

// UUIDValue returns copied bytes for pgx, or an invalid pgtype.UUID (SQL NULL)
// when unassigned. It does not revalidate a caller-mutated array.
//
// Deprecated: Its pgtype signature keeps pgx in the module graph of every uuid
// consumer, and v3 removes it. Code that only passes ID to pgx needs no
// change, because pgx then encodes canonical text through Value. Direct
// callers import github.com/faustbrian/go-identifier/uuid/pgxuuid/v2 and call
// pgxuuid.ID(id).UUIDValue() instead. To keep binary encoding after v3,
// optionally call pgxuuid.Register on the type map, for example in
// pgxpool.Config.AfterConnect.
func (id ID) UUIDValue() (pgtype.UUID, error) {
	if id.IsZero() {
		return pgtype.UUID{}, nil
	}

	return pgtype.UUID{Bytes: id.Bytes(), Valid: true}, nil
}

// V4Generator generates UUIDv4 values and is safe for concurrent New calls when
// constructed with NewV4Generator. Each Read of a caller-provided reader is
// serialized; the concurrency-safe crypto/rand.Reader default is used directly.
// The zero value is not ready for use. The reader is borrowed, never closed;
// sharing it outside this generator requires caller-owned synchronization.
// A custom reader must not reenter this generator while its Read lock is held.
type V4Generator struct {
	entropy io.Reader
}

// NewV4Generator constructs a random UUID generator. A nil reader selects
// crypto/rand.Reader for this generator instance.
func NewV4Generator(entropy io.Reader) *V4Generator {
	if entropy == nil {
		return &V4Generator{entropy: cryptorand.Reader}
	}

	return &V4Generator{entropy: &lockedReader{reader: entropy}}
}

// New reads 16 entropy bytes and sets the RFC 9562 section 5.4 version/variant.
// Reader failures return a zero ID and identifier.ErrEntropy, hiding the cause.
// It can block on the reader and provides no cancellation or timeout.
func (generator *V4Generator) New() (ID, error) {
	var id ID
	if _, err := io.ReadFull(generator.entropy, id[:]); err != nil {
		return ID{}, fmt.Errorf("%w: UUIDv4 entropy source failed", identifier.ErrEntropy)
	}
	id[6] = id[6]&0x0f | 0x40
	id[8] = id[8]&0x3f | 0x80

	return id, nil
}

type lockedReader struct {
	mutex  sync.Mutex
	reader io.Reader
}

func (reader *lockedReader) Read(destination []byte) (int, error) {
	reader.mutex.Lock()
	defer reader.mutex.Unlock()

	return reader.reader.Read(destination)
}

// V7Generator serializes New calls and owns the resulting monotonic sequence.
// Construct it with NewV7Generator; its zero value is not ready for use and it
// must not be copied after first use. Clock and entropy are borrowed, not closed.
// They run under the generator lock, must not reenter it, and need their own
// synchronization if shared outside this generator. No cross-instance or
// cross-process uniqueness is guaranteed.
type V7Generator struct {
	mutex       sync.Mutex
	clock       identifier.Clock
	entropy     io.Reader
	initialized bool
	lastMillis  int64
	last        ID
}

// NewV7Generator constructs a monotonic UUIDv7 generator. Nil inputs select a
// system clock and crypto/rand.Reader for this generator instance.
func NewV7Generator(clock identifier.Clock, entropy io.Reader) *V7Generator {
	if clock == nil {
		clock = identifier.ClockFunc(time.Now)
	}
	if entropy == nil {
		entropy = cryptorand.Reader
	}

	return &V7Generator{clock: clock, entropy: entropy}
}

// New generates an RFC 9562 section 5.7 UUIDv7. A new millisecond reads fresh
// entropy; same-millisecond calls increment the 74-bit random field, revealing
// local issuance order. Invalid 48-bit Unix milliseconds, rollback, exhausted
// sequence space, and reader failures return a zero ID with identifier.ErrInvalid,
// ErrClockRollback, ErrOverflow, or ErrEntropy respectively. Failed calls do not
// advance the committed sequence, but may consume entropy. The clock and reader
// can block; New provides no cancellation or timeout.
func (generator *V7Generator) New() (ID, error) {
	generator.mutex.Lock()
	defer generator.mutex.Unlock()

	milliseconds := generator.clock.Now().UnixMilli()
	if milliseconds < 0 || milliseconds > maximumUnixMillis {
		return ID{}, fmt.Errorf("%w: UUIDv7 timestamp is outside 48 bits", identifier.ErrInvalid)
	}
	if generator.initialized && milliseconds < generator.lastMillis {
		return ID{}, fmt.Errorf("%w: UUIDv7 clock moved backward", identifier.ErrClockRollback)
	}
	if generator.initialized && milliseconds == generator.lastMillis {
		id := generator.last
		if !incrementV7(&id) {
			return ID{}, fmt.Errorf("%w: UUIDv7 random field", identifier.ErrOverflow)
		}
		generator.last = id

		return id, nil
	}

	var random [10]byte
	if _, err := io.ReadFull(generator.entropy, random[:]); err != nil {
		return ID{}, fmt.Errorf("%w: UUIDv7 entropy source failed", identifier.ErrEntropy)
	}

	var id ID
	value := uint64(milliseconds)
	for position := 5; position >= 0; position-- {
		// #nosec G115 -- the low byte is selected intentionally before shifting.
		id[position] = byte(value)
		value >>= 8
	}
	id[6] = 0x70 | random[0]&0x0f
	id[7] = random[1]
	id[8] = 0x80 | random[2]&0x3f
	copy(id[9:], random[3:])

	generator.initialized = true
	generator.lastMillis = milliseconds
	generator.last = id

	return id, nil
}

// RFC 9562 section 6.2 permits monotonic counters. Carry skips the version and
// variant bits, preserving all 74 payload bits (IDENTIFIER-UUID-DEC-002;
// TestV7GenerationAcceptsTimestampAndCarryBoundaries). The caller increments a
// copy so exhaustion cannot corrupt the last successfully issued UUID.
func incrementV7(id *ID) bool {
	for position := 15; position >= 9; position-- {
		id[position]++
		if id[position] != 0 {
			return true
		}
	}

	lowVariant := (id[8] & 0x3f) + 1
	id[8] = 0x80 | lowVariant&0x3f
	if lowVariant != 0x40 {
		return true
	}

	id[7]++
	if id[7] != 0 {
		return true
	}

	lowVersion := (id[6] & 0x0f) + 1
	id[6] = 0x70 | lowVersion&0x0f

	return lowVersion != 0x10
}
