package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_countTrees(t *testing.T) {

	cases := []struct {
		name   string
		input  string
		output int
	}{
		{
			name:   "one square 1",
			input:  "#...#\n.....\n.....\n.....\n#...#",
			output: 1,
		},
		{
			name:   "one square 2",
			input:  ".#..#\n.....\n.....\n.#..#\n.....",
			output: 1,
		},
		{
			name:   "one square 3",
			input:  ".....\n.....\n.##..\n.##..\n.....",
			output: 1,
		},
		{
			name:   "one square 4",
			input:  "#.###\n.##.#\n##.##\n.#.#.\n.##.#",
			output: 1,
		},
		{
			name:   "two square 1",
			input:  "#..#\n.##.\n.##.\n#..#",
			output: 2,
		},
		{
			name:   "two square 2",
			input:  "#...#\n.....\n..#.#\n.....\n#.#.#",
			output: 2,
		},
		{
			name:   "two square 3",
			input:  "#...#..\n.......\n..#...#\n.......\n#...#..\n.......\n..#...#",
			output: 2,
		},
		{
			name:   "two square 4",
			input:  ".##..\n.##.#\n.....\n#.##.\n..##.",
			output: 2,
		},
		{
			name:   "five square",
			input:  "#.#.#\n.....\n#.#.#\n.....\n#.#.#",
			output: 5,
		},
		{
			name:   "thirty squares",
			input:  "#####\n#####\n#####\n#####\n#####",
			output: 30,
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			count := countSquares(tt.input)
			assert.Equal(t, tt.output, count)
		})
	}
}

func Test_countRotatedSquares(t *testing.T) {
	cases := []struct {
		name   string
		input  string
		output int
	}{
		{
			name:   "one square 1",
			input:  "#...#\n.....\n.....\n.....\n#...#",
			output: 1,
		},
		{
			name:   "one square 2",
			input:  ".#...\n....#\n.....\n#....\n...#.",
			output: 1,
		},
		{
			name:   "one square 3",
			input:  "..#..\n.....\n#...#\n.....\n..#..",
			output: 1,
		},
		{
			name:   "one square 4",
			input:  "....#..\n.......\n#......\n.......\n......#\n.......\n..#....",
			output: 1,
		},
		{
			name:   "six squares 1",
			input:  "#..#..#\n.......\n.......\n#..#..#\n.......\n.......\n#..#..#",
			output: 6,
		},
		{
			name:   "six squares 2",
			input:  "..#....\n....#..\n.#....#\n...#...\n#....#.\n..#....\n....#..",
			output: 6,
		},
		{
			name:   "five squares",
			input:  "#.###\n.##.#\n##.##\n.#.#.\n.##.#",
			output: 5,
		},
		{
			name:   "196 squares",
			input:  "#######\n#######\n#######\n#######\n#######\n#######\n#######",
			output: 196,
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			count := countRotatedSquares(tt.input)
			assert.Equal(t, tt.output, count)
		})
	}
}
