package day_03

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
			name: "example-1-1",
			args: args{
				lines: disk_io.ReadLines("example-input-1-1.txt"),
			},
			want: "1",
		},
		{
			name: "example-1-2",
			args: args{
				lines: disk_io.ReadLines("example-input-1-2.txt"),
			},
			want: "1",
		},
		{
			name: "example-1-3",
			args: args{
				lines: disk_io.ReadLines("example-input-1-3.txt"),
			},
			want: "1",
		}, {
			name: "example-1-4",
			args: args{
				lines: disk_io.ReadLines("example-input-1-4.txt"),
			},
			want: "1",
		}, {
			name: "example-2-1",
			args: args{
				lines: disk_io.ReadLines("example-input-2-1.txt"),
			},
			want: "2",
		},
		{
			name: "example-2-2",
			args: args{
				lines: disk_io.ReadLines("example-input-2-2.txt"),
			},
			want: "2",
		},
		{
			name: "example-2-3",
			args: args{
				lines: disk_io.ReadLines("example-input-2-3.txt"),
			},
			want: "2",
		},
		{
			name: "example-2-4",
			args: args{
				lines: disk_io.ReadLines("example-input-2-4.txt"),
			},
			want: "2",
		},
		{
			name: "example-5",
			args: args{
				lines: disk_io.ReadLines("example-input-5.txt"),
			},
			want: "5",
		},
		{
			name: "example-30",
			args: args{
				lines: disk_io.ReadLines("example-input-30.txt"),
			},
			want: "30",
		},
		{
			name: "actual",
			args: args{
				lines: disk_io.ReadLines("input.txt"),
			},
			want: "331",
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
			name: "example-p2-1-1",
			args: args{
				lines: disk_io.ReadLines("example-input-p2-1-1.txt"),
			},
			want: "1",
		},
		{
			name: "example-p2-1-2",
			args: args{
				lines: disk_io.ReadLines("example-input-p2-1-2.txt"),
			},
			want: "1",
		},
		{
			name: "example-p2-1-3",
			args: args{
				lines: disk_io.ReadLines("example-input-p2-1-3.txt"),
			},
			want: "1",
		},
		{
			name: "example-p2-5",
			args: args{
				lines: disk_io.ReadLines("example-input-p2-5.txt"),
			},
			want: "5",
		},
		{
			name: "example-p2-6-1",
			args: args{
				lines: disk_io.ReadLines("example-input-p2-6-1.txt"),
			},
			want: "6",
		},
		{
			name: "example-p2-6-2",
			args: args{
				lines: disk_io.ReadLines("example-input-p2-6-2.txt"),
			},
			want: "6",
		},
		{
			name: "example-p2-196",
			args: args{
				lines: disk_io.ReadLines("example-input-p2-196.txt"),
			},
			want: "196",
		},
		{
			name: "actual",
			args: args{
				lines: disk_io.ReadLines("input.txt"),
			},
			want: "1369",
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
