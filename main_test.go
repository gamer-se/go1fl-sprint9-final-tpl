package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name    string
		size    int
		wantLen int
	}{
		{name: "zero size", size: 0, wantLen: 0},
		{name: "negative size", size: -5, wantLen: 0},
		{name: "one element", size: 1, wantLen: 1},
		{name: "many elements", size: 1000, wantLen: 1000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := generateRandomElements(tt.size)

			if data == nil {
				t.Fatalf("generateRandomElements(%d) returned nil, want empty slice", tt.size)
			}

			if len(data) != tt.wantLen {
				t.Fatalf("len = %d, want %d", len(data), tt.wantLen)
			}

			for i, value := range data {
				if value <= 0 {
					t.Errorf("data[%d] = %d, want positive number", i, value)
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
		{name: "nil slice", data: nil, want: 0},
		{name: "empty slice", data: []int{}, want: 0},
		{name: "one element", data: []int{42}, want: 42},
		{name: "max at the beginning", data: []int{9, 1, 5, 3}, want: 9},
		{name: "max in the middle", data: []int{1, 5, 9, 3}, want: 9},
		{name: "max at the end", data: []int{1, 5, 3, 9}, want: 9},
		{name: "all equal", data: []int{7, 7, 7, 7}, want: 7},
		{name: "negative numbers", data: []int{-10, -3, -7}, want: -3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maximum(tt.data)
			if got != tt.want {
				t.Errorf("maximum(%v) = %d, want %d", tt.data, got, tt.want)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{name: "nil slice", data: nil, want: 0},
		{name: "empty slice", data: []int{}, want: 0},
		{name: "one element", data: []int{42}, want: 42},
		{name: "less elements than chunks", data: []int{3, 8, 1}, want: 8},
		{name: "exactly CHUNKS elements", data: []int{1, 2, 3, 4, 5, 6, 7, 8}, want: 8},
		{name: "max in the first chunk", data: []int{100, 1, 2, 3, 4, 5, 6, 7, 8, 9}, want: 100},
		// 10 элементов на 8 частей: максимум в "хвосте", который достаётся последней части
		{name: "max in the remainder", data: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 100}, want: 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maxChunks(tt.data)
			if got != tt.want {
				t.Errorf("maxChunks(%v) = %d, want %d", tt.data, got, tt.want)
			}
		})
	}
}

func TestMaxChunksEqualsMaximum(t *testing.T) {
	// размер специально не делится на CHUNKS без остатка
	data := generateRandomElements(100_003)

	want := maximum(data)
	got := maxChunks(data)

	if got != want {
		t.Errorf("maxChunks = %d, maximum = %d, want equal results", got, want)
	}
}
