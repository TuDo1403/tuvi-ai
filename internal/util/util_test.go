package util_test

import (
	"reflect"
	"testing"
	"tuvi/internal/util"
)

func TestCompareArray(t *testing.T) {
	tests := []struct {
		a        []int
		b        []int
		expected bool
	}{
		{
			a:        []int{1, 2, 3},
			b:        []int{3, 2, 1},
			expected: true,
		},
		{
			a:        []int{1, 2, 3},
			b:        []int{4, 5, 6},
			expected: false,
		},
	}

	for _, test := range tests {
		result := util.Compare(test.a, test.b)
		if result != test.expected {
			t.Errorf("Compare(%v, %v) = %v; want %v", test.a, test.b, result, test.expected)
		}
	}
}

func TestCombine(t *testing.T) {
	tests := []struct {
		input    []int
		r        int
		expected [][]int
	}{
		{
			input:    []int{1, 2, 3},
			r:        2,
			expected: [][]int{{1, 2}, {1, 3}, {2, 3}},
		},
		{
			input:    []int{1, 2, 3, 4},
			r:        3,
			expected: [][]int{{1, 2, 3}, {1, 2, 4}, {1, 3, 4}, {2, 3, 4}},
		},
	}

	for _, test := range tests {
		result := util.Combine(test.input, test.r)
		if !reflect.DeepEqual(result, test.expected) {
			t.Errorf("Combine(%v, %d) = %v; want %v", test.input, test.r, result, test.expected)
		}
	}
}
