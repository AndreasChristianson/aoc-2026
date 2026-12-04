package day_02

import (
	"strconv"
	"strings"
)

type direction int

const (
	red direction = iota
	orange
	yellow
	green
	blue
	violet
)

func getAlmostMaxDistance(dir direction) direction {
	switch dir {
	case red:
		return violet
	default:
		return dir - 1
	}
}

func calculateMoveDistance(pos direction, dest direction) int64 {
	if dest > pos {
		return int64(dest - pos)
	} else {
		return int64(6 - (pos - dest))
	}
}

func calculateRouteDistance(directions []direction) int64 {
	result := int64(0)

	pos := red
	for _, dir := range directions {
		result += calculateMoveDistance(pos, dir)
		pos = dir
	}
	return result
}

func part1(lines []string) (output string) {
	runes := []rune(lines[0])
	directions := make([]direction, len(runes))
	for index, r := range runes {
		dir := direction(strings.IndexRune("roygbv", r))
		directions[index] = dir
	}
	result := calculateRouteDistance(directions)

	return strconv.FormatInt(result, 10)
}

func part2(lines []string) (output string) {

	runes := []rune(lines[0])
	options := make(map[direction]int64)
	for _, r := range runes {
		dir := direction(strings.IndexRune("roygbv", r))
		options[dir]++
	}

	result := int64(0)

	pos := red
	for range runes {
		potential := pos
		for {
			if options[potential] > 0 {
				options[potential]--
				result += calculateMoveDistance(pos, potential)
				pos = potential
				break
			} else {
				potential = getAlmostMaxDistance(potential)
			}
		}
	}
	return strconv.FormatInt(result, 10)
}
