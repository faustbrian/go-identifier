# Serialization

[Documentation map](index.md) · [Repository README](../README.md)
[Next: API map](api.md)

Every family supports canonical text, JSON strings, binary encoding,
`database/sql.Scanner`, and `driver.Valuer`. An unassigned Go value generally
maps to SQL `NULL` and JSON `null`. TypeID follows the official Go
implementation instead: its zero value is the valid unprefixed all-zero TypeID
and serializes as `00000000000000000000000000`. Invalid values are rejected
before replacing the receiver.

UUID, ULID, and KSUID binary encodings are their raw 16-, 16-, and 20-byte
representations. TypeID binary encoding is canonical text because the prefix
is part of the value. NanoID binary encoding is its configured text.

For PostgreSQL UUID columns, pgx reads and writes `uuid.ID` directly: in v2
through its deprecated `ScanUUID` and `UUIDValue` methods, and after v3 through
`Scan` and `Value`. Both read paths reject an unsupported version or variant,
so callers that only pass `uuid.ID` to pgx need no change. The separate
`github.com/faustbrian/go-identifier/uuid/pgxuuid/v2` module provides
`pgxuuid.ID`, which implements `pgtype.UUIDScanner` and `pgtype.UUIDValuer` for
code that called the deprecated methods directly. v3 removes them, so that the
`uuid` package no longer brings pgx into a consumer's module graph.

Custom NanoID decoding needs its configuration. Call `nanoid.Prepare(config)`
before JSON, binary, or SQL decoding; a zero `nanoid.ID` uses the default
alphabet and size.

Marshal methods return newly allocated byte slices. `Bytes` methods return
arrays by value, so callers cannot mutate an identifier through an alias.
