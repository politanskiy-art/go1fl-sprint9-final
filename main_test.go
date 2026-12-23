package main

import (
	"math"
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name    string
		size    int
		wantLen int
	}{
		{"negative size", -1, 0},
		{"zero size", 0, 0},
		{"one element", 1, 1},
		{"many elements", 1000, 1000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := generateRandomElements(tt.size)
			if len(data) != tt.wantLen {
				t.Fatalf("len(generateRandomElements(%d)) = %d, want %d", tt.size, len(data), tt.wantLen)
			}
			for i, value := range data {
				if value <= 0 {
					t.Errorf("data[%d] = %d, want a positive number", i, value)
				}
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"nil", nil, 0},
		{"empty", []int{}, 0},
		{"one element", []int{42}, 42},
		{"first", []int{9, 3, 1}, 9},
		{"middle", []int{2, 8, 4}, 8},
		{"last", []int{1, 3, 7}, 7},
		{"repeated maximum", []int{5, 1, 5}, 5},
		{"all equal", []int{3, 3, 3}, 3},
		{"negative values", []int{-9, -2, -4}, -2},
		{"integer limits", []int{math.MinInt, 0, math.MaxInt}, math.MaxInt},
		{"one per chunk", []int{1, 4, 3, 9, 5, 6, 8, 2}, 9},
		{"remainder", []int{8, 7, 6, 5, 4, 3, 2, 1, 10}, 10},
		{"multiple per chunk", []int{2, 1, 4, 3, 6, 5, 8, 7, 10, 9, 16, 11, 12, 13, 14, 15}, 16},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maximum(tt.data); got != tt.want {
				t.Errorf("maximum(%v) = %d, want %d", tt.data, got, tt.want)
			}
			if got := maxChunks(tt.data); got != tt.want {
				t.Errorf("maxChunks(%v) = %d, want %d", tt.data, got, tt.want)
			}
		})
	}
}
