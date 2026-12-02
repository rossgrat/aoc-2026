package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_calcPointDistance(t *testing.T) {
	cases := []struct {
		name             string
		currentPoint     int
		nextPoint        int
		expectedDistance int
	}{
		{
			name:             "red to orange",
			currentPoint:     Red,
			nextPoint:        Orange,
			expectedDistance: 1,
		},
		{
			name:             "violet to red (wrap)",
			currentPoint:     Violet,
			nextPoint:        Red,
			expectedDistance: 1,
		},
		{
			name:             "violet to violet (max)",
			currentPoint:     Violet,
			nextPoint:        Violet,
			expectedDistance: 6,
		},
		{
			name:             "green to violet",
			currentPoint:     Green,
			nextPoint:        Violet,
			expectedDistance: 2,
		},
		{
			name:             "green to orange",
			currentPoint:     Green,
			nextPoint:        Orange,
			expectedDistance: 4,
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			distance := calcPointDistance(tt.currentPoint, tt.nextPoint)
			assert.Equal(t, tt.expectedDistance, distance)
		})
	}
}

func Test_optimizeInstructions(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "correctly order",
			input:    "vgbyor",
			expected: "rvbgyo",
		},
		{
			name:     "test 1",
			input:    "vrvbvg",
			expected: "rvvvbg",
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			instructions := optimizeDistance(tt.input)
			assert.Equal(t, tt.expected, instructions)
		})
	}

}

func Test_calcDistance(t *testing.T) {
	cases := []struct {
		name             string
		input            string
		expectedDistance int
	}{
		{
			name:             "test 1",
			input:            "roygbv",
			expectedDistance: 11,
		},
		{
			name:             "test 2",
			input:            "vbgyor",
			expectedDistance: 30,
		},
		{
			name:             "test 3",
			input:            "vvvvvv",
			expectedDistance: 35,
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			distance := calcDistance(tt.input)
			assert.Equal(t, tt.expectedDistance, distance)
		})
	}
}
