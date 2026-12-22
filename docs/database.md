# Database behavior

[Documentation map](index.md) · [Repository README](../README.md)
[Next: API map](api.md)

Use PostgreSQL `uuid` for UUID values. UUIDv7 generally improves B-tree page
locality over UUIDv4, but the timestamp prefix exposes creation time and does
not make the value globally sequential. pgx reads `uuid.ID` through `Scan` and
writes it as 16-byte binary or SQL `NULL`; after v3 removes the deprecated pgx
methods, `pgxuuid.Register` from the
`github.com/faustbrian/go-identifier/uuid/pgxuuid/v2` module keeps that binary
encoding.

Store ULID as `char(26)` or a binary 16-byte value only after choosing one
representation for every reader. A binary migration changes collation and
tooling behavior even when values round-trip. Consistent uppercase or lowercase
ULID text sorts in bytewise/C collation; mixed case is rejected and
locale-specific collations must be tested. `driver.Valuer` and `String` retain
canonical uppercase output; callers writing an established lowercase schema
must pass `StringLower()` explicitly.

Store TypeID in a text column up to 90 bytes. A mixed-prefix index sorts by
prefix before time. If time locality is required across types, store the UUID
suffix in a separate native UUID column and keep the prefix as constrained
metadata.

Store KSUID as `char(27)` under bytewise collation or as 20 binary bytes. Its
locality is only second-granular. Store NanoID as exact-case text under a
case-sensitive collation; it has no locality benefit.

Unique constraints remain required for every family. Collision probability,
monotonic generation, or node ownership never replaces a database constraint.
Never regenerate an identifier during replication, import, or retry.
