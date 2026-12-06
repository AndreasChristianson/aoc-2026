package day_05

import (
	"aoc-2026/internal/ints"
	"math"
	"strconv"
	"strings"
)

type Button interface {
	press(in int64) (out int64)
}
type AppendButton struct {
	value int64
}

func (a *AppendButton) press(in int64) (out int64) {
	return in*int64(math.Pow10(ints.Base10Length(int(a.value)))) + a.value
}

type MultiplyButton struct {
	value int64
}

func (a *MultiplyButton) press(in int64) (out int64) {
	return in * a.value
}

type DivideButton struct {
	value int64
}

func (a *DivideButton) press(in int64) (out int64) {
	return in / a.value
}

type ReplaceButton struct {
	from string
	to   string
}

func (a *ReplaceButton) press(in int64) (out int64) {
	result, err := strconv.ParseInt(strings.ReplaceAll(strconv.FormatInt(in, 10), a.from, a.to), 10, 64)
	if err != nil {
		panic(err)
	}
	return result
}

type OctalButton struct {
}

func (a *OctalButton) press(in int64) (out int64) {
	asString := strconv.FormatInt(in, 8)
	result, err := strconv.ParseInt(asString, 10, 64)
	if err != nil {
		panic(err)
	}
	return result
}

type BackspaceButton struct {
}

func (a *BackspaceButton) press(in int64) (out int64) {
	asString := strconv.FormatInt(in, 10)
	newString := asString[:len(asString)-1]
	if newString == "" {
		return 0
	}
	result, err := strconv.ParseInt(newString, 10, 64)
	if err != nil {
		panic(err)
	}
	return result
}
