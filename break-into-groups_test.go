package slices_test

import (
	"testing"

	"github.com/adampresley/slices"
)

func TestBreakIntoGroups(t *testing.T) {
	want := [][]int{
		{1, 2},
		{3, 4},
		{5, 6},
	}

	input := []int{1, 2, 3, 4, 5, 6}
	got := slices.BreakIntoGroups(input, 2)

	if len(got) != len(want) {
		t.Errorf("Expected %d groups, got %d", len(want), len(got))
	}

	for group := range got {
		assertSlicesEqual(t, got[group], want[group])
	}
}
