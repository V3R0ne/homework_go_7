// Package leetcode содержит пять итоговых задач, пересказанных своими словами.
package leetcode

// BinarySearch704 возвращает индекс target в отсортированном срезе или -1.
// Оригинал: https://leetcode.com/problems/binary-search/
func BinarySearch704(values []int, target int) int {
	left, right := 0, len(values)-1

	for left <= right {
		mid := left + (right-left)/2

		if values[mid] == target {
			return mid
		}

		if values[mid] < target {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}

	return -1
}

// RemoveDuplicates26 оставляет в начале отсортированного среза по одному
// экземпляру каждого значения и возвращает длину уникального префикса.
// Оригинал: https://leetcode.com/problems/remove-duplicates-from-sorted-array/
func RemoveDuplicates26(values []int) int {
	if len(values) == 0 {
		return 0
	}

	k := 1

	for i := 1; i < len(values); i++ {
		if values[i] != values[k-1] {
			values[k] = values[i]
			k++
		}
	}

	return k
}

// MoveZeroes283 переносит нули в конец, сохраняя порядок ненулевых значений.
// Оригинал: https://leetcode.com/problems/move-zeroes/
func MoveZeroes283(values []int) {
	k := 0

	for i := 0; i < len(values); i++ {
		if values[i] != 0 {
			values[k], values[i] = values[i], values[k]
			k++
		}
	}
}

// SortedSquares977 возвращает квадраты отсортированного среза в порядке
// возрастания за O(n) времени.
// Оригинал: https://leetcode.com/problems/squares-of-a-sorted-array/
func SortedSquares977(values []int) []int {
	result := make([]int, len(values))
	left, right := 0, len(values)-1

	for i := len(values) - 1; i >= 0; i-- {
		leftSquare := values[left] * values[left]
		rightSquare := values[right] * values[right]

		if leftSquare > rightSquare {
			result[i] = leftSquare
			left++
		} else {
			result[i] = rightSquare
			right--
		}
	}

	return result
}

// MajorityElement169 возвращает значение, встречающееся больше len(values)/2 раз.
// Вход гарантированно содержит такой элемент.
// Оригинал: https://leetcode.com/problems/majority-element/
func MajorityElement169(values []int) int {
	candidate, count := 0, 0

	for _, value := range values {
		if count == 0 {
			candidate = value
		}

		if value == candidate {
			count++
		} else {
			count--
		}
	}

	return candidate
}
