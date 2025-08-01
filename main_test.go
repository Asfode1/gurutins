package main

import (
	"testing"
)

// Тестирует функцию генерации слайса случайных чисел
func TestGenerateRandomElements(t *testing.T) {
	// Крайний случай: длина 0
	data := generateRandomElements(0)
	if len(data) != 0 {
		t.Errorf("Ожидался пустой слайс, получили длину %d", len(data))
	}

	// Длина 1
	data = generateRandomElements(1)
	if len(data) != 1 {
		t.Errorf("Ожидалась длина 1, получили %d", len(data))
	}

	// Общий случай: длина 10
	data = generateRandomElements(10)
	if len(data) != 10 {
		t.Errorf("Ожидалась длина 10, получили %d", len(data))
	}
}

// Тестирует функцию поиска максимума в слайсе
func TestMaximum(t *testing.T) {
	// Тест на пустой слайс
	if max := maximum([]int{}); max != 0 {
		t.Errorf("Пустой слайс должен возвращать 0, получили %d", max)
	}
	// Один элемент
	if max := maximum([]int{42}); max != 42 {
		t.Errorf("Ожидали 42, получили %d", max)
	}
	// Несколько элементов, положительные
	if max := maximum([]int{1, 5, 3, 2}); max != 5 {
		t.Errorf("Ожидали 5, получили %d", max)
	}
	// Отрицательные значения
	if max := maximum([]int{-10, -5, -20}); max != -5 {
		t.Errorf("Ожидали -5, получили %d", max)
	}
}

// Тестирует функцию многопоточного поиска максимума через каналы
func TestMaxChunksChannel(t *testing.T) {
	// Тест пустого слайса
	if max := maxChunksChannel([]int{}); max != 0 {
		t.Errorf("Пустой слайс должен возвращать 0, получили %d", max)
	}

	// Тест с одним элементом
	arr := []int{10}
	if max := maxChunksChannel(arr); max != 10 {
		t.Errorf("Ожидали 10, получили %d", max)
	}

	// Тест с несколькими элементами
	arr = []int{1, 3, 2, 9, 7, 5, 8}
	if max := maxChunksChannel(arr); max != 9 {
		t.Errorf("Ожидали 9, получили %d", max)
	}

	// Тест с большими данными и распределением по чанкам
	arr = []int{1, 2, 3, 50, 20, 40, 10, 9, 100, 70, 60, 30, 80, 5, 0}
	if max := maxChunksChannel(arr); max != 100 {
		t.Errorf("Ожидали 100, получили %d", max)
	}
}
