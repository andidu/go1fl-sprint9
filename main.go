package main

import (
	"math/rand"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

var rnd = rand.New(rand.NewSource(time.Now().UnixNano()))

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return nil
	}

	var slice = make([]int, size)
	for i := range size {
		slice[i] = rnd.Int()
	}

	return slice
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}
	var max = data[0]

	for _, item := range data {
		if item > max {
			max = item
		}
	}

	return max
}

// // maxChunks returns the maximum number of elements in a chunks.
// func maxChunks(data []int) int {
// 	// ваш код здесь
// }

// func main() {
// 	fmt.Printf("Генерируем %d целых чисел", SIZE)
// 	// ваш код здесь

// 	fmt.Println("Ищем максимальное значение в один поток")
// 	// ваш код здесь

// 	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

// 	fmt.Printf("Ищем максимальное значение в %d потоков", CHUNKS)
// 	// ваш код здесь

// 	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
// }
