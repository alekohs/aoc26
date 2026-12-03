package shared

import (
	"maps"
	"slices"
)

type StringMap map[string][]string

func GroupBy[T any, K comparable](items []T, keyFn func(T) K) map[K][]T {
	grouped := make(map[K][]T)

	for _, item := range items {
		k := keyFn(item)
		grouped[k] = append(grouped[k], item)
	}

	return grouped
}

func (m StringMap) Sort(sortFn func(a, b string) int) StringMap {
	keys := m.sortedKeys(sortFn)
	sorted := make(map[string][]string)
	for _, k := range keys {
		sorted[k] = m[k]
	}

	return sorted
}

func (m StringMap) Top(take int, sortFn func(a, b string) int) StringMap {
	top := make(map[string][]string)
	for _, k := range m.sortedKeys(sortFn)[:take] {
		top[k] = m[k]
	}

	return top
}

func (m StringMap) sortedKeys(sortFn func(a, b string) int) []string {
	keys := slices.Collect(maps.Keys(m))
	slices.SortFunc(keys, sortFn)
	return keys
}

/// 2D section

func Make2D[T any](r, c int) [][]T {
	matrix := make([][]T, r)
	rows := make([]T, r*c)
	for i, startRow := 0, 0; i < r; i, startRow = i+1, startRow+c {
		endRow := startRow + c
		matrix[i] = rows[startRow:endRow:endRow]
	}
	return matrix
}

// ConvertTo2D [Convert an array to a multi dimensional array]
func ConvertTo2D[T any](array []T, cols int, selectFn func([]T, [][]T) [][]T) [][]T {
	mArray := Make2D[T](len(array), cols)
	result := selectFn(array, mArray)

	return result
}
