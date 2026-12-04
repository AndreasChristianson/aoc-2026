package day_03

import (
	"aoc-2026/internal/grid"
	"aoc-2026/internal/int_point/int_point_2d"
	"strconv"
)

func part1(lines []string) (output string) {
	g := grid.New(lines, toTree)

	return strconv.FormatInt(countTrees(g), 10)
}

func countTrees(g *grid.Grid[treeType]) int64 {
	var result int64
	for loc := range g.Locations() {
		result += countSquares(g, loc)
	}
	return result / 4
}

func countSquares(g *grid.Grid[treeType], loc int_point_2d.Location) int64 {
	var count int64
	for i := 0; i < g.Width; i++ {
		dist := i - loc.Col
		squares :=
			[]bool{
				allFilled(g, loc, loc.Shift(0, dist), loc.Shift(dist, 0), loc.Shift(dist, dist)),
				allFilled(g, loc, loc.Shift(0, dist), loc.Shift(-dist, 0), loc.Shift(-dist, dist)),
			}
		for _, square := range squares {
			if square {
				count++
			}
		}
	}
	return count - 2
}

func allFilled(g *grid.Grid[treeType], one int_point_2d.Location, two int_point_2d.Location, three int_point_2d.Location, four int_point_2d.Location) bool {
	_, foundOne := g.GetByLocation(one)
	_, foundTwo := g.GetByLocation(two)
	_, foundThree := g.GetByLocation(three)
	_, foundFour := g.GetByLocation(four)
	return foundOne && foundTwo && foundThree && foundFour
}

type treeType int

const (
	Tree treeType = iota
	Empty
)

func toTree(value int32) (treeType, bool) {
	if value == '#' {
		return Tree, true
	}
	return Empty, false
}

func part2(lines []string) (output string) {
	g := grid.New(lines, toTree)

	return strconv.FormatInt(countRotatedTrees(g), 10)
}

func countRotatedTrees(g *grid.Grid[treeType]) int64 {
	var result int64

	for location := range g.Locations() {
		var found int64
		for otherLocation := range g.Locations() {
			rowDelta, colDelta := otherLocation.Delta(location)
			thirdLocation := location.Shift(-colDelta, rowDelta)
			fourthLocation := otherLocation.Shift(-colDelta, rowDelta)
			_, itemAtThirdLocation := g.GetByLocation(thirdLocation)
			_, itemAtFourthLocation := g.GetByLocation(fourthLocation)
			if itemAtFourthLocation && itemAtThirdLocation {
				found++
			}
		}
		found--
		//found /= 2
		result += found
	}
	return result / 4
}
