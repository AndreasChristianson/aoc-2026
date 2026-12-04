package day_04

import (
	"strconv"
)

func part1(lines []string) (output string) {
	var result int64
	for _, line := range lines {
		runes := []rune(line)
		size := findMinSize(runes)
		result += size
	}
	return strconv.FormatInt(result, 10)
}

func part2(lines []string) (output string) {
	var runes []rune
	for _, line := range lines {
		runes = append(runes, []rune(line)...)
	}
	var result = findMinSize(runes)
	return strconv.FormatInt(result, 10)
}

func findMinSize(runes []rune) int64 {
	for potentialSize := 1; potentialSize <= len(runes); potentialSize++ {
		success := trySize(potentialSize, runes)
		if success {
			return int64(potentialSize)
		}
	}
	panic("no solution found")
}

func trySize(potentialSize int, runes []rune) bool {
	potentialInstructions := make([]rune, potentialSize)
	for i := range potentialInstructions {
		potentialInstructions[i] = '?'
	}
	for page := 0; page*potentialSize < len(runes); page++ {
		for index := 0; page*potentialSize+index < len(runes) && index < potentialSize; index++ {
			needed := runes[page*potentialSize+index]
			current := potentialInstructions[index]
			if needed == '?' {
				continue
			}
			if current != '?' && current != needed {
				return false
			}
			potentialInstructions[index] = needed
		}
	}
	return true
}
