package slices_test

import (
	"strings"
	"testing"

	"github.com/adampresley/slices"
)

func TestFilter(t *testing.T) {
	input := []string{"Adam", "Bob", "Damn"}
	want := []string{"Adam", "Damn"}

	got := slices.Filter(input, func(item string) bool {
		return strings.Contains(strings.ToLower(item), "dam")
	})

	assertSlicesEqual(t, want, got)
}
