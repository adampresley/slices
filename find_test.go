package slices_test

import (
	"testing"

	"github.com/adampresley/slices"
)

func TestFind(t *testing.T) {
	input := []int{1, 5, 12, 10, 2, 11}
	want := 12

	got := slices.Find(input, func(item int) bool {
		return item > 10
	})

	if got != want {
		t.Errorf("Expected %d, got %d", want, got)
	}
}
