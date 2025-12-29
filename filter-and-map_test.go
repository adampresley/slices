package slices_test

import (
	"strconv"
	"testing"

	"github.com/adampresley/slices"
)

func TestFilterAndMap(t *testing.T) {
	t.Run("filter and map even integers to strings", func(t *testing.T) {
		input := []int{1, 2, 3, 4, 5, 6}

		result := slices.FilterAndMap(input, func(item int) (string, bool) {
			if item%2 == 0 {
				return strconv.Itoa(item * 10), true
			}

			return "", false
		})

		expected := []string{"20", "40", "60"}

		assertEqualLen(t, expected, result)
		assertSlicesEqual(t, expected, result)
	})

	t.Run("empty input slice", func(t *testing.T) {
		input := []int{}

		result := slices.FilterAndMap(input, func(item int) (int, bool) {
			return item * 2, true
		})

		assertZeroLen(t, result)
	})

	t.Run("nil input", func(t *testing.T) {
		var input []int = nil

		result := slices.FilterAndMap(input, func(item int) (int, bool) {
			return item, true
		})

		expected := []int{}

		assertZeroLen(t, result)
		assertSlicesEqual(t, expected, result)
	})
}

func TestFilterAndMapWithIndex(t *testing.T) {
	t.Run("filter and map even integers to strings", func(t *testing.T) {
		input := []int{1, 2, 3, 4, 5, 6}

		result := slices.FilterAndMapWithIndex(input, func(item int, index int) (string, bool) {
			if item%2 == 0 {
				return strconv.Itoa(item * 10), true
			}

			return "", false
		})

		expected := []string{"20", "40", "60"}

		assertEqualLen(t, expected, result)
		assertSlicesEqual(t, expected, result)
	})

	t.Run("empty input slice", func(t *testing.T) {
		input := []int{}

		result := slices.FilterAndMapWithIndex(input, func(item int, index int) (int, bool) {
			return item * 2, true
		})

		assertZeroLen(t, result)
	})

	t.Run("use index in transformation", func(t *testing.T) {
		input := []string{"apple", "banana", "cherry", "date"}

		result := slices.FilterAndMapWithIndex(input, func(item string, index int) (string, bool) {
			if index%2 == 0 {
				return item + "_even", true
			}
			return "", false
		})

		expected := []string{"apple_even", "cherry_even"}

		assertEqualLen(t, expected, result)
		assertSlicesEqual(t, expected, result)
	})

	t.Run("nil input", func(t *testing.T) {
		var input []int = nil

		result := slices.FilterAndMapWithIndex(input, func(item int, index int) (int, bool) {
			return item, true
		})

		expected := []int{}

		assertZeroLen(t, result)
		assertSlicesEqual(t, expected, result)
	})
}
