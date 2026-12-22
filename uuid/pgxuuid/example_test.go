package pgxuuid_test

import (
	"fmt"

	"github.com/faustbrian/go-identifier/v2/uuid"
	"github.com/faustbrian/go-identifier/uuid/pgxuuid/v2"
)

// Replace the deprecated uuid.ID pgx methods with conversions to ID.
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
