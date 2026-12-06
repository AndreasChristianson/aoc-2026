package day_05

import (
	"aoc-2026/internal/combinatorics"
	"aoc-2026/internal/slices"
	slices2 "slices"
	"strconv"
)

func part1(lines []string) (output string) {
	buttons := parseLines(lines[0])
	combos := combinatorics.GeneratePermutations(buttons, 3)
	numbers := make([]int64, len(combos))
	for i, combo := range combos {
		numbers[i] = pressButtons(combo, 0)
	}
	numbers = slices.Unique(numbers)
	var result int64
	for _, num := range numbers {
		result += num
	}
	return strconv.FormatInt(result, 10)
}

func pressButtons(combo []Button, start int64) int64 {
	current := start
	for _, button := range combo {
		current = button.press(current)
	}
	return current
}

func part2(lines []string) (output string) {
	buttons := parseLines(lines[0])
	reached := make([]int64, 0, 256)
	waveFront := make([]int64, 1, 256)
	waveFront[0] = 0
	for len(waveFront) > 0 {
		item := waveFront[0]
		waveFront = waveFront[1:]
		if slices2.Contains(reached, item) {
			continue
		}
		reached = append(reached, item)
		for _, button := range buttons {
			result := button.press(item)
			if result > 9999 {
				continue
			}
			waveFront = append(waveFront, result)
		}
	}
	var result int64
	for _, num := range reached {
		result += num
	}
	return strconv.FormatInt(result, 10)
}
