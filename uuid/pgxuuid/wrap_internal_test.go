package pgxuuid

import (
	"testing"

	"github.com/faustbrian/go-identifier/v2/uuid"
)

func TestWrapPlansSelectOnlyIdentifierUUIDs(t *testing.T) {
	if _, next, ok := tryWrapEncodePlan(uuid.ID{1}); !ok || next != (ID{1}) {
		t.Fatalf("encode wrap = %v, %v", next, ok)
	}
	if _, _, ok := tryWrapEncodePlan([16]byte{1}); ok {
		t.Fatal("encode wrap must ignore other [16]byte types")
	}

	target := uuid.ID{}
	if _, next, ok := tryWrapScanPlan(&target); !ok || next != (*ID)(&target) {
		t.Fatalf("scan wrap = %v, %v", next, ok)
	}
	if _, _, ok := tryWrapScanPlan(target); ok {
		t.Fatal("scan wrap must require a pointer target")
	}
}
