package main

import (
	"fmt"
	"math/rand"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// Генерация случайных чисел
func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}
	data := make([]int, size)
	for i := 0; i < size; i++ {
		data[i] = rand.Int()
	}
	return data
}

// Поиск максимума в слайсе
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}
	maxVal := data[0]
	for _, v := range data[1:] {
		if v > maxVal {
			maxVal = v
		}
	}
	return maxVal
}

// Многопоточный поиск максимума с каналами
func maxChunksChannel(data []int) int {
	if len(data) == 0 {
		return 0
	}

	chunkSize := len(data) / CHUNKS
	if chunkSize == 0 {
		return maximum(data)
	}

	maxChan := make(chan int, CHUNKS)
	for i := 0; i < CHUNKS; i++ {
		start := i * chunkSize
		end := start + chunkSize
		if i == CHUNKS-1 {
			end = len(data)
		}
		go func(s, e int) {
			maxChan <- maximum(data[s:e])
		}(start, end)
	}

	// Собираем максимальные значения из каналов
	maxValues := make([]int, 0, CHUNKS)
	for i := 0; i < CHUNKS; i++ {
		val := <-maxChan
		maxValues = append(maxValues, val)
	}
	
	// Находим общий максимум
	finalMax := maximum(maxValues)
	return finalMax
}

func main() {
    fmt.Printf("Генерируем %d целых положительных чисел\n", SIZE)
    data := generateRandomElements(SIZE)

    // Последовательный поиск максимального значения
    fmt.Println("Ищем максимальное значение в один поток")
    start := time.Now()
    max := maximum(data)
    elapsed := time.Since(start).Microseconds()
    fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n\n", max, elapsed)

    // Параллельный поиск с использованием горутин и слайса
    fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
    start = time.Now()
    max = maxChunksChannel(data)
    elapsed = time.Since(start).Microseconds()
    fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n", max, elapsed)
}


