package pgxuuid_test

import (
	"fmt"

	"github.com/faustbrian/go-identifier/v2/uuid"
	"github.com/faustbrian/go-identifier/uuid/pgxuuid/v2"
	"github.com/jackc/pgx/v5/pgtype"
)

// Register a connection's type map once, for example from
// pgxpool.Config.AfterConnect:
//
//	config.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
//		pgxuuid.Register(conn.TypeMap())
//		return nil
//	}
func ExampleRegister() {
	typeMap := pgtype.NewMap()
	pgxuuid.Register(typeMap)

	id, err := uuid.Parse("017f22e2-79b0-7cc3-98c4-dc0c0c07398f")
	if err != nil {
		panic(err)
	}
	encoded, err := typeMap.Encode(pgtype.UUIDOID, pgtype.BinaryFormatCode, id, nil)
	if err != nil {
		panic(err)
	}

	var decoded uuid.ID
	if err := typeMap.Scan(pgtype.UUIDOID, pgtype.BinaryFormatCode, encoded, &decoded); err != nil {
		panic(err)
	}
	fmt.Println(len(encoded), decoded)
	// Output: 16 017f22e2-79b0-7cc3-98c4-dc0c0c07398f
}

// Call the pgx methods directly through a conversion.
func ExampleID() {
	id, err := uuid.Parse("017f22e2-79b0-7cc3-98c4-dc0c0c07398f")
	if err != nil {
		panic(err)
	}

	value, err := pgxuuid.ID(id).UUIDValue()
	if err != nil {
		panic(err)
	}

	var scanned uuid.ID
	if err := (*pgxuuid.ID)(&scanned).ScanUUID(value); err != nil {
		panic(err)
	}
	fmt.Println(scanned == id)
	// Output: true
}
