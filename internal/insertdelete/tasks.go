// Package insertdelete содержит упражнения на изменение срезов.
package insertdelete

// InsertAt вставляет value перед index. При неверном index возвращает исходный
// срез и false.
func InsertAt(values []int, index, value int) ([]int, bool) {
	// TODO: задача 04.1; контракт и подсказка — в docs/.
	if index < 0 || index > len(values) {
		return values, false
	}
	values = append(values, 0)
	copy(values[index+1:], values[index:])
	values[index] = value
	return values, true
}

// DeleteAt удаляет элемент с сохранением порядка.
func DeleteAt(values []int, index int) ([]int, bool) {
	// TODO: задача 04.2; контракт и подсказка — в docs/.
	if index < 0 || index >= len(values) {
		return values, false
	}
	copy(values[index:], values[index+1:])
	values[len(values)-1] = 0
	values = values[:len(values)-1]
	return values, true
}

// DeleteUnordered удаляет элемент за O(1), порядок можно изменить.
func DeleteUnordered(values []int, index int) ([]int, bool) {
	// TODO: задача 04.3; контракт и подсказка — в docs/.
	if index < 0 || index >= len(values) {
		return values, false
	}
	values[index] = values[len(values)-1]
	values[len(values)-1] = 0
	values = values[:len(values)-1]
	return values, true
}

// RemoveElement переносит все значения, не равные target, в начало того же
// среза и возвращает новую логическую длину k.
// Адаптация LeetCode 27: https://leetcode.com/problems/remove-element/
func RemoveElement(values []int, target int) int {
	// TODO: задача 04.4; контракт и подсказка — в docs/.
	k := 0
	for _, v := range values {
		if v != target {
			values[k] = v
			k++
		}
	}
	return k
}

// MergeSorted объединяет два отсортированных среза в новый отсортированный.
// Идея адаптирована из LeetCode 88: https://leetcode.com/problems/merge-sorted-array/
func MergeSorted(first, second []int) []int {
	// TODO: задача 04.5; контракт и подсказка — в docs/.
	result := make([]int, 0, len(first)+len(second))
	i, j := 0, 0

	for i < len(first) || j < len(second) {
		if i < len(first) && (j >= len(second) || first[i] <= second[j]) {
			result = append(result, first[i])
			i++
		} else {
			result = append(result, second[j])
			j++
		}
	}
	return result
}
