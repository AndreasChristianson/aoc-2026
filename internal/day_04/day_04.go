package day_04

import (
	"aoc-2026/internal/combinatorics"
	"aoc-2026/internal/strings"
	"strconv"
	strings2 "strings"
)

const (
	red    = 'r'
	orange = 'o'
	yellow = 'y'
	green  = 'g'
	blue   = 'b'
	violet = 'v'
)

func part1(lines []string) (output string) {
	var result int64
	for _, line := range lines {
		runes := []rune(line)
		size := findMinSize(runes)
		result += size
		//foundInstructions := instructions(line)
		//result += int64(len(foundInstructions))
	}
	return strconv.FormatInt(result, 10)
}

func instructions(line string) string {
	runes := []rune{red, orange, yellow, green, blue, violet}
	for potentialSize := 1; potentialSize <= len(line); potentialSize++ {
		for _, instructions := range combinatorics.GeneratePermutations(runes, potentialSize) {
			label := computeLabel(instructions, len(line))
			if newLabelMatches(label, line) {
				return strings.JoinRunes(instructions, "")
			}
		}
	}
	panic("no solution found")
}

func newLabelMatches(newLabel string, oldLabel string) bool {
	runes := []rune(newLabel)
	for index, r := range oldLabel {
		if r == '?' {
			continue
		}
		if runes[index] != r {
			return false
		}
	}
	return true
}

func computeLabel(instructions []rune, labelLength int) string {
	instructionString := strings.JoinRunes(instructions, "")
	fullLabel := strings2.Repeat(instructionString, labelLength/len(instructionString)+1)
	return fullLabel[:labelLength]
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
