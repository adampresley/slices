package slices_test

import (
	"testing"

	"github.com/adampresley/slices"
)

func TestMerge(t *testing.T) {
	sliceA := []string{"A", "B", "D"}
	sliceB := []string{"B", "E", "F"}

	want := []string{"A", "B", "D", "E", "F"}
	got := slices.Merge(sliceA, sliceB)

	assertSlicesEqual(t, want, got)
}
