package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name         string
		size         int
		expectedSize int
	}{
		{name: "нулевой размер", size: 0, expectedSize: 0},
		{name: "отрицательный размер", size: -5, expectedSize: 0},
		{name: "один элемент", size: 1, expectedSize: 1},
		{name: "много элементов", size: 1000, expectedSize: 1000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			elements := generateRandomElements(tt.size)

			require.Len(t, elements, tt.expectedSize)
			for i, value := range elements {
				assert.Positive(t, value, "элемент с индексом %d не положительный", i)
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		{name: "nil-слайс", data: nil, expected: 0},
		{name: "пустой слайс", data: []int{}, expected: 0},
		{name: "один элемент", data: []int{42}, expected: 42},
		{name: "максимум в начале", data: []int{9, 3, 5, 1}, expected: 9},
		{name: "максимум в конце", data: []int{1, 3, 5, 9}, expected: 9},
		{name: "максимум в середине", data: []int{1, 9, 5, 3}, expected: 9},
		{name: "одинаковые элементы", data: []int{7, 7, 7}, expected: 7},
		{name: "отрицательные элементы", data: []int{-5, -1, -10}, expected: -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, maximum(tt.data))
		})
	}
}
