package main

import (
	"fmt"
	"math/rand"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements возвращает слайс заданного размера, заполненный случайными положительными числами.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return nil
	}

	elements := make([]int, size)
	for i := range elements {
		elements[i] = rand.Int()
	}

	return elements
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	generateRandomElements(SIZE)
}
