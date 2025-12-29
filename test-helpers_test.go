package slices_test

import "testing"

func assertEqualLen[T any](t *testing.T, expected, actual []T) {
	if len(expected) != len(actual) {
		t.Errorf("Expected length to be %d, got %d", len(expected), len(actual))
	}
}

func assertLen[T any](t *testing.T, length int, actual []T) {
	if length != len(actual) {
		t.Errorf("Expected length to be %d, got %d", length, len(actual))
	}
}

func assertZeroLen[T any](t *testing.T, actual []T) {
	if len(actual) > 0 {
		t.Error("Expected slice to be empty, got non-empty")
	}
}

func assertSlicesEqual[T comparable](t *testing.T, a, b []T) {
	if len(a) != len(b) {
		t.Errorf("Expected slices of equal length, got %d and %d", len(a), len(b))
		return
	}

	for i, v := range a {
		if v != b[i] {
			t.Errorf("Expected slice element at index %d to be %v, got %v", i, v, b[i])
			return
		}
	}
}
