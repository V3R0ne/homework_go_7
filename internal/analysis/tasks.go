// Package analysis содержит упражнения, которые проверяют не только ответ,
// но и свойства алгоритма: число сравнений и сохранность входных данных.
package analysis

// SearchReport описывает результат поиска и число сравнений с элементами.
type SearchReport struct {
	Index       int
	Found       bool
	Comparisons int
}

// LinearWithSteps выполняет линейный поиск со счётчиком сравнений.
func LinearWithSteps(values []int, target int) SearchReport {
	report := SearchReport{Index: -1}

	for i, value := range values {
		report.Comparisons++

		if value == target {
			report.Index = i
			report.Found = true
			return report
		}
	}

	return report
}

// BinaryWithSteps выполняет бинарный поиск со счётчиком сравнений.
func BinaryWithSteps(values []int, target int) SearchReport {
	report := SearchReport{Index: -1}
	left, right := 0, len(values)-1

	for left <= right {
		mid := left + (right-left)/2
		report.Comparisons++

		if values[mid] == target {
			report.Index = mid
			report.Found = true
			return report
		}

		if values[mid] < target {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}

	return report
}

// CountInversions считает пары i < j, для которых values[i] > values[j].
// Простое решение с двумя циклами имеет O(n²) времени и O(1) памяти.
func CountInversions(values []int) int {
	count := 0

	for i := 0; i < len(values); i++ {
		for j := i + 1; j < len(values); j++ {
			if values[i] > values[j] {
				count++
			}
		}
	}

	return count
}

// IsPermutation сообщает, содержат ли два среза одинаковые значения
// с одинаковым количеством повторов, независимо от порядка.
func IsPermutation(first, second []int) bool {
	if len(first) != len(second) {
		return false
	}

	counts := make(map[int]int)

	for _, value := range first {
		counts[value]++
	}

	for _, value := range second {
		if counts[value] == 0 {
			return false
		}
		counts[value]--
	}

	return true
}

// SortedCopy возвращает отсортированную копию и не меняет вход.
func SortedCopy(values []int) []int {
	result := make([]int, len(values))
	copy(result, values)

	for i := 1; i < len(result); i++ {
		current := result[i]
		j := i - 1

		for j >= 0 && result[j] > current {
			result[j+1] = result[j]
			j--
		}

		result[j+1] = current
	}

	return result
}
