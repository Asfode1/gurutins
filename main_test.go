package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Табличный тест для generateRandomElements с testify
func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name     string
		size     int
		expected int // ожидаемая длина слайса
	}{
		{"zero size", 0, 0},
		{"one element", 1, 1},
		{"ten elements", 10, 10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := generateRandomElements(tt.size)
			assert.Lenf(t, result, tt.expected, "generateRandomElements(%d) вернул слайс длины %d", tt.size, len(result))
		})
	}
}

// Табличный тест для maximum с testify
func TestMaximum(t *testing.T) {
	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		{"empty slice", []int{}, 0},
		{"single element", []int{42}, 42},
		{"positive numbers", []int{1, 5, 3, 2}, 5},
		{"negative numbers", []int{-10, -5, -20}, -5},
		{"all equal", []int{7, 7, 7}, 7},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maximum(tt.data)
			assert.Equalf(t, tt.expected, got, "maximum(%v)", tt.data)
		})
	}
}

// Табличный тест для maxChunksChannel с testify
func TestMaxChunksChannel(t *testing.T) {
	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		{"empty slice", []int{}, 0},
		{"single element", []int{10}, 10},
		{"several elements", []int{1, 3, 2, 9, 7, 5, 8}, 9},
		{"distributed chunks", []int{1, 2, 3, 50, 20, 40, 10, 9, 100, 70, 60, 30, 80, 5, 0}, 100},
		{"all equal", []int{4, 4, 4, 4}, 4},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maxChunksChannel(tt.data)
			assert.Equalf(t, tt.expected, got, "maxChunksChannel(%v)", tt.data)
		})
	}
}
