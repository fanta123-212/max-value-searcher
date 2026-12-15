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
