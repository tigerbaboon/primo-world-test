package main

import (
	"reflect"
	"testing"
)

func TestMerge(t *testing.T) {
	tests := []struct {
		name        string
		collection1 []int // max to min
		collection2 []int // min to max
		collection3 []int // min to max
		expected    []int
	}{
		{
			name:        "Basic test with positive numbers",
			collection1: []int{5, 3, 1},
			collection2: []int{0, 2, 4},
			collection3: []int{6, 8, 10},
			expected:    []int{0, 1, 2, 3, 4, 5, 6, 8, 10},
		},
		{
			name:        "Test with empty collections",
			collection1: []int{},
			collection2: []int{},
			collection3: []int{},
			expected:    []int{},
		},
		{
			name:        "Test with one empty collection",
			collection1: []int{},
			collection2: []int{1, 3, 5},
			collection3: []int{2, 4, 6},
			expected:    []int{1, 2, 3, 4, 5, 6},
		},
		{
			name:        "Test with negative numbers",
			collection1: []int{10, 0, -5}, // max to min
			collection2: []int{-2, 4, 8},  // min to max
			collection3: []int{-10, 5, 9}, // min to max
			expected:    []int{-10, -5, -2, 0, 4, 5, 8, 9, 10},
		},
		{
			name:        "Test with duplicates",
			collection1: []int{3, 2, 1},
			collection2: []int{2, 3, 4},
			collection3: []int{1, 5},
			expected:    []int{1, 1, 2, 2, 3, 3, 4, 5},
		},
		{
			name:        "Test with single elements",
			collection1: []int{10},
			collection2: []int{5},
			collection3: []int{1},
			expected:    []int{1, 5, 10},
		},
		{
			name:        "Test with collection 1 reverse sorted check",
			collection1: []int{7, 6, 5},
			collection2: []int{1, 2},
			collection3: []int{3, 4},
			expected:    []int{1, 2, 3, 4, 5, 6, 7},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Merge(tt.collection1, tt.collection2, tt.collection3)
			if len(got) == 0 && len(tt.expected) == 0 {
				return
			}
			if !reflect.DeepEqual(got, tt.expected) {
				t.Errorf("Merge() = %v, want %v", got, tt.expected)
			}
		})
	}
}
