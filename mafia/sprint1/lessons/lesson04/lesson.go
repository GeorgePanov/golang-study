package lesson04

import (
	"fmt"
	"sort"
)

// Мапы
func Run() {
	testString := []string{"go", "java", "go"}
	fmt.Println(TopKFrequent(testString, 5))

	fmt.Println(DedupePreserveOrder([]string{"a", "b", "a", "c"}))
}

func TopKFrequent(words []string, k int) []string {
	if len(words) == 0 || k <= 0 {
		return []string{}
	}

	result := make(map[string]int)

	for _, word := range words {
		result[word]++
	}

	kStrings := make([]string, 0, len(result))

	for key, _ := range result {
		kStrings = append(kStrings, key)
	}

	sort.Slice(kStrings, func(i, j int) bool {
		return result[kStrings[i]] > result[kStrings[j]]
	})
	splitIndex := min(k, len(kStrings))
	return kStrings[:splitIndex]
}

func DedupePreserveOrder(items []string) []string {
	if len(items) == 0 || items == nil {
		return nil
	}

	orderMap := make(map[string]int)

	for i, value := range items {
		if _, ok := orderMap[value]; !ok {
			orderMap[value] = i
		}
	}

	resultSlice := make([]string, 0, len(orderMap))

	for key := range orderMap {
		resultSlice = append(resultSlice, key)
	}

	sort.Slice(resultSlice, func(i, j int) bool {
		return orderMap[resultSlice[i]] < orderMap[resultSlice[j]]
	})

	return resultSlice
}
