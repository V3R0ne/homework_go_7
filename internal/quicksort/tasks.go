// Package quicksort содержит упражнения на разбиение и рекурсию.
package quicksort

// Partition разносит значения вокруг элемента values[right] и возвращает его
// окончательный индекс. Все значения слева должны быть меньше pivot, справа —
// больше или равны ему.
func Partition(values []int, left, right int) int {
	pivot := values[right]
	i := left

	for j := left; j < right; j++ {
		if values[j] < pivot {
			values[i], values[j] = values[j], values[i]
			i++
		}
	}

	values[i], values[right] = values[right], values[i]
	return i
}

// QuickSort сортирует values по возрастанию на месте.
func QuickSort(values []int) {
	if len(values) <= 1 {
		return
	}

	pivot := Partition(values, 0, len(values)-1)

	QuickSort(values[:pivot])
	QuickSort(values[pivot+1:])
}

// QuickSortDescending сортирует values по убыванию на месте.
func QuickSortDescending(values []int) {
	QuickSort(values)

	for i, j := 0, len(values)-1; i < j; i, j = i+1, j-1 {
		values[i], values[j] = values[j], values[i]
	}
}

// QuickSortCopy возвращает отсортированную копию и не меняет входной срез.
func QuickSortCopy(values []int) []int {
	result := make([]int, len(values))
	copy(result, values)

	QuickSort(result)
	return result
}

// SortArray возвращает values, отсортированный без библиотечной сортировки.
// Адаптация LeetCode 912: https://leetcode.com/problems/sort-an-array/
func SortArray(values []int) []int {
	QuickSort(values)
	return values
}
