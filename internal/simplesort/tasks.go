// Package simplesort содержит упражнения на базовые сортировки.
package simplesort

// BubbleSort сортирует values по возрастанию обменом соседних элементов.
func BubbleSort(values []int) {
	for i := 0; i < len(values)-1; i++ {
		for j := 0; j < len(values)-i-1; j++ {
			if values[j] > values[j+1] {
				values[j], values[j+1] = values[j+1], values[j]
			}
		}
	}
}

// SelectionSort сортирует values, выбирая минимум для каждой позиции.
func SelectionSort(values []int) {
	for i := 0; i < len(values)-1; i++ {
		minIndex := i
		for j := i + 1; j < len(values); j++ {
			if values[j] < values[minIndex] {
				minIndex = j
			}
		}
		values[i], values[minIndex] = values[minIndex], values[i]
	}
}

// InsertionSort вставляет каждый следующий элемент в отсортированную левую часть.
func InsertionSort(values []int) {
	for i := 1; i < len(values); i++ {
		current := values[i]
		j := i - 1

		for j >= 0 && values[j] > current {
			values[j+1] = values[j]
			j--
		}

		values[j+1] = current
	}
}

// IsSorted сообщает, отсортирован ли срез по неубыванию.
func IsSorted(values []int) bool {
	for i := 1; i < len(values); i++ {
		if values[i] < values[i-1] {
			return false
		}
	}
	return true
}

// SortColors сортирует срез, содержащий только 0, 1 и 2, за O(n) времени
// и O(1) дополнительной памяти.
// Адаптация LeetCode 75: https://leetcode.com/problems/sort-colors/
func SortColors(values []int) {
	left, current, right := 0, 0, len(values)-1

	for current <= right {
		switch values[current] {
		case 0:
			values[left], values[current] = values[current], values[left]
			left++
			current++
		case 1:
			current++
		case 2:
			values[current], values[right] = values[right], values[current]
			right--
		}
	}
}
