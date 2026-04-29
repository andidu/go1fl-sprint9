package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

var rnd = rand.New(rand.NewSource(time.Now().UnixNano()))

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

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

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}

	var dataSize int = len(data)
	var goroutinesCount int = min(int(CHUNKS), dataSize)

	var maximums = make([]int, goroutinesCount)

	// we use float batchSize so that the remainder (dataSize % goroutinesCount) is spead evenly among the batches
	var batchSize float64 = float64(dataSize) / float64(goroutinesCount)
	var wg sync.WaitGroup

	for i := range goroutinesCount {
		var startIndex = int(float64(i) * batchSize)
		var endIndex = int(float64(i+1) * batchSize)
		if i == goroutinesCount-1 {
			endIndex = dataSize
		}

		wg.Add(1)
		go func(startIndex, endIndex int) {
			defer wg.Done()
			var max = maximum(data[startIndex:endIndex])
			maximums[i] = max
		}(startIndex, endIndex)
		wg.Wait()
	}
	return maximum(maximums)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел", SIZE)
	var slice = generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	consecutiveTimeStart := time.Now()
	max := maximum(slice)
	consecutiveTimeEnd := time.Now()
	elapsed := consecutiveTimeEnd.Sub(consecutiveTimeStart).Milliseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	concurrentTimeStart := time.Now()
	max = maxChunks(slice)
	concurrentTimeEnd := time.Now()
	elapsed = concurrentTimeEnd.Sub(concurrentTimeStart).Milliseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
