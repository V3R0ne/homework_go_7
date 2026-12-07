// Package maps содержит упражнения на индексы и частоты.
package maps

import "slices"

// Frequencies возвращает количество появлений каждого числа.
func Frequencies(values []int) map[int]int {
	// TODO: задача 03.1; контракт и подсказка — в docs/.
	result := make(map[int]int)
	for _, value := range values {
		result[value]++
	}
	return result
}

// FirstIndex возвращает map из значения в индекс его первого появления.
func FirstIndex(values []int) map[int]int {
	// TODO: задача 03.2; контракт и подсказка — в docs/.
	result := make(map[int]int)
	for i, value := range values {
		if _, ok := result[value]; !ok {
			result[value] = i
		}
	}
	return result
}

// ContainsDuplicate сообщает, встречается ли число хотя бы дважды.
// Адаптация LeetCode 217: https://leetcode.com/problems/contains-duplicate/
func ContainsDuplicate(values []int) bool {
	// TODO: задача 03.3; контракт и подсказка — в docs/.
	result := make(map[int]struct{})
	for _, value := range values {
		if _, ok := result[value]; ok {
			return true
		}
		result[value] = struct{}{}
	}
	return false
}

// TwoSum возвращает индексы двух разных элементов с суммой target.
// Адаптация LeetCode 1: https://leetcode.com/problems/two-sum/
func TwoSum(values []int, target int) ([2]int, bool) {
	// TODO: задача 03.4; контракт и подсказка — в docs/.
	numToTarget := make(map[int]int)
	for i, value := range values {
		if _, ok := numToTarget[target-value]; ok {
			return [2]int{numToTarget[target-value], i}, true
		}
		numToTarget[value] = i
	}
	return [2]int{}, false
}

// UniqueIntersection возвращает уникальные общие числа по возрастанию.
// Адаптация LeetCode 349: https://leetcode.com/problems/intersection-of-two-arrays/
func UniqueIntersection(first, second []int) []int {
	// TODO: задача 03.5; контракт и подсказка — в docs/.
	mapSet := make(map[int]bool)
	result := make([]int, 0)
	for _, value := range first {
		mapSet[value] = true
	}
	for _, value := range second {
		if _, ok := mapSet[value]; ok {
			result = append(result, value)
			delete(mapSet, value)
		}
	}

	slices.Sort(result)
	return result
}
