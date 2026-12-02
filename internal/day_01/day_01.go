package day_01

import (
	"cmp"
	"maps"
	"slices"
	"strconv"
)

func getFreqMap(lines []string) ([]int64, map[int64]int64) {
	frequency := make(map[int64]int64)
	for _, line := range lines {
		value, err := strconv.Atoi(line)
		if err != nil {
			panic(err)
		}
		frequency[int64(value)]++
	}
	sortedKeys := slices.SortedFunc(maps.Keys(frequency), func(a int64, b int64) int {
		return cmp.Compare(frequency[a], frequency[b])
	})
	return sortedKeys, frequency
}
func part1(lines []string) (output string) {
	sortedKeys, _ := getFreqMap(lines)
	result := int64(1)
	for _, key := range sortedKeys[len(sortedKeys)-3:] {
		result *= key
	}
	return strconv.FormatInt(result, 10)
}

func part2(lines []string) (output string) {
	sortedKeys, _ := getFreqMap(lines)
	result := int64(1)
	for _, key := range sortedKeys[:3] {
		result *= key
	}
	return strconv.FormatInt(result, 10)
}
