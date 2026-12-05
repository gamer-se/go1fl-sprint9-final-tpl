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

// maxRandomValue is the upper bound for generated numbers.
const maxRandomValue = 1_000_000_000

// generateRandomElements generates a slice of random positive integers.
// For size <= 0 it returns an empty slice.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}

	data := make([]int, size)
	for i := range data {
		// rand.Intn возвращает число от 0 до maxRandomValue-1,
		// прибавляем 1, чтобы все числа были положительными
		data[i] = rand.Intn(maxRandomValue) + 1
	}

	return data
}

// maximum returns the maximum element of the slice.
// For an empty slice it returns 0.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}

	maxValue := data[0]
	for _, value := range data[1:] {
		if value > maxValue {
			maxValue = value
		}
	}

	return maxValue
}

// maxChunks returns the maximum element of the slice.
// The slice is split into CHUNKS parts, the maximum of each part
// is found in a separate goroutine, then the maximum of these maximums is returned.
func maxChunks(data []int) int {
	// если элементов меньше, чем частей, делить слайс нет смысла
	// (сюда же попадает пустой слайс)
	if len(data) < CHUNKS {
		return maximum(data)
	}

	chunkSize := len(data) / CHUNKS
	chunkMaximums := make([]int, CHUNKS)

	var wg sync.WaitGroup

	for i := 0; i < CHUNKS; i++ {
		start := i * chunkSize
		end := start + chunkSize

		// длина слайса может не делиться на CHUNKS без остатка,
		// поэтому последняя часть забирает все оставшиеся элементы
		if i == CHUNKS-1 {
			end = len(data)
		}

		wg.Add(1)
		go func(index int, chunk []int) {
			defer wg.Done()
			// каждая горутина пишет только в свою ячейку, гонки данных нет
			chunkMaximums[index] = maximum(chunk)
		}(i, data[start:end])
	}

	wg.Wait()

	return maximum(chunkMaximums)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	maxValue := maximum(data)
	elapsed := time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n", maxValue, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	maxValue = maxChunks(data)
	elapsed = time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n", maxValue, elapsed)
}
