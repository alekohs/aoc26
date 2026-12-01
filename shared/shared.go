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
	for _, k := range m.sortedKeys(sortFn)[:take]{
		top[k] = m[k]
	}

	return top
}

func (m StringMap) sortedKeys(sortFn func(a, b string) int) []string {
	keys := slices.Collect(maps.Keys(m))
	slices.SortFunc(keys, sortFn)
	return keys
}
