// Package search содержит упражнения на поиск в срезах.
package search

// LinearSearch возвращает индекс target или -1.
func LinearSearch(values []int, target int) int {
	// TODO: задача 02.1; контракт и подсказка — в docs/.
	for i, v := range values {
		if v == target {
			return i
		}
	}
	return -1
}

// FirstIndex возвращает первое вхождение target или -1.
func FirstIndex(values []int, target int) int {
	// TODO: задача 02.2; контракт и подсказка — в docs/.
	for i, v := range values {
		if v == target {
			return i
		}
	}
	return -1
}

// BinarySearch ищет target в отсортированном по возрастанию срезе.
func BinarySearch(values []int, target int) int {
	// TODO: задача 02.3; контракт и подсказка — в docs/.
	left, right := 0, len(values)
	for left < right {
		mid := left + (right-left)/2

		if values[mid] == target {
			return mid
		}

		if values[mid] < target {
			left = mid + 1
		} else {
			right = mid
		}
	}
	return -1
}

// SearchInsert возвращает индекс target или место его вставки с сохранением
// порядка. Адаптация LeetCode 35: https://leetcode.com/problems/search-insert-position/
func SearchInsert(values []int, target int) int {
	// TODO: задача 02.4; контракт и подсказка — в docs/.
	left, right := 0, len(values)
	for left < right {
		mid := left + (right-left)/2

		if values[mid] < target {
			left = mid + 1
		} else {
			right = mid
		}
	}
	return left
}

// CountOccurrencesSorted считает target в отсортированном срезе.
// Требуемое время — O(log n), поэтому линейный проход не подходит.
func CountOccurrencesSorted(values []int, target int) int {
	firstIndex := SearchInsert(values, target)
	lastIndex := func(values []int, target int) int {
		left, right := 0, len(values)
		for left < right {
			mid := left + (right-left)/2

			if values[mid] <= target {
				left = mid + 1
			} else {
				right = mid
			}
		}
		return left
	}
	return lastIndex(values, target) - firstIndex
}
