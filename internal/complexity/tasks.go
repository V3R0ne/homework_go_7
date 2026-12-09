// Package complexity содержит первые упражнения на подсчёт операций.
package complexity

// MiddleElement возвращает средний элемент и true.
// Для пустого среза возвращает 0, false. При чётной длине берём правый из двух
// центральных элементов: индекс len(values)/2.
func MiddleElement(values []int) (int, bool) {
	if len(values) == 0 {
		return 0, false
	}
	return values[len(values)/2], true
}

// Sum возвращает сумму всех элементов.
func Sum(values []int) int {
	sum := 0
	for _, value := range values {
		sum += value
	}
	return sum
}

// CountEven возвращает количество чётных элементов.
func CountEven(values []int) int {
	count := 0
	for _, value := range values {
		if value%2 == 0 {
			count++
		}
	}
	return count
}

// PairCount возвращает число уникальных пар индексов i < j.
func PairCount(values []int) int {
	return len(values) * (len(values) - 1) / 2
}

// HalvingSteps возвращает число делений n примерно пополам до значения <= 1.
func HalvingSteps(n int) int {
	count := 0
	for n > 1 {
		if n%2 == 0 {
			n = n / 2
		} else {
			n = n/2 + 1
		}
		count++
	}
	return count
}
