package highlight

import (
	"slices"
	"testing"
)

func TestStyleNamesAreSortedAndIncludeDefault(t *testing.T) {
	names := StyleNames()
	if !slices.IsSorted(names) {
		t.Fatalf("highlight style names are not sorted: %v", names)
	}
	if !slices.Contains(names, "github") {
		t.Fatalf("highlight style names missing github: %v", names)
	}
}

func TestStyleExists(t *testing.T) {
	if !StyleExists("github") {
		t.Fatal("expected github style to exist")
	}
	if StyleExists("missing-style") {
		t.Fatal("expected missing style not to exist")
	}
}
