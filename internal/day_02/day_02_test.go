package day_02

import (
	"aoc-2026/internal/disk_io"
	"testing"
)

func TestPart1(t *testing.T) {
	type args struct {
		lines []string
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{
			name: "example",
			args: args{
				lines: []string{"roygbv"},
			},
			want: "11",
		},
		{
			name: "example-2",
			args: args{
				lines: []string{"vbgyor"},
			},
			want: "30",
		},
		{
			name: "example-3",
			args: args{
				lines: []string{"vvvvvv"},
			},
			want: "35",
		},
		{
			name: "actual",
			args: args{
				lines: disk_io.ReadLines("input.txt"),
			},
			want: "3958",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := part1(tt.args.lines); got != tt.want {
				t.Errorf("part1() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPart2(t *testing.T) {
	type args struct {
		lines []string
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{
			name: "example",
			args: args{
				lines: []string{"vrvbvg"},
			},
			want: "33",
		},
		{
			name: "example-2",
			args: args{
				lines: []string{"groovyyoyo"},
			},
			want: "55",
		},
		{
			name: "example-3",
			args: args{
				lines: []string{"roygbvroygbvroygbv"},
			},
			want: "103",
		},
		{
			name: "actual",
			args: args{
				lines: disk_io.ReadLines("input.txt"),
			},
			want: "6511",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := part2(tt.args.lines); got != tt.want {
				t.Errorf("part2() = %v, want %v", got, tt.want)
			}
		})
	}
}
