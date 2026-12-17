package main

import "testing"

func Test_appendWith(t *testing.T) {
	cases := []struct {
		name     string
		val      int
		display  int
		expected int
	}{
		{
			name:     "append first digit",
			val:      9,
			display:  0,
			expected: 9,
		},
		{
			name:     "append zero",
			val:      0,
			display:  42,
			expected: 420,
		},
	}

	for _, tt := range cases {
		t.Run(
			tt.name,
			func(t *testing.T) {
				op := appendWith(tt.val)
				got := op(tt.display)
				if got != tt.expected {
					t.Errorf(
						"appendWith(%d)(%d) = %d, want %d",
						tt.val,
						tt.display,
						got,
						tt.expected,
					)
				}
			},
		)
	}
}

func Test_multiplyBy(t *testing.T) {
	cases := []struct {
		name     string
		factor   int
		display  int
		expected int
	}{
		{
			name:     "multiply by six",
			factor:   6,
			display:  7,
			expected: 42,
		},
		{
			name:     "multiply zero",
			factor:   7,
			display:  0,
			expected: 0,
		},
	}

	for _, tt := range cases {
		t.Run(
			tt.name,
			func(t *testing.T) {
				op := multiplyBy(tt.factor)
				got := op(tt.display)
				if got != tt.expected {
					t.Errorf(
						"multiplyBy(%d)(%d) = %d, want %d",
						tt.factor,
						tt.display,
						got,
						tt.expected,
					)
				}
			},
		)
	}
}

func Test_divideBy(t *testing.T) {
	cases := []struct {
		name     string
		divisor  int
		display  int
		expected int
	}{
		{
			name:     "exact division",
			divisor:  2,
			display:  42,
			expected: 21,
		},
		{
			name:     "discard remainder",
			divisor:  2,
			display:  9,
			expected: 4,
		},
	}

	for _, tt := range cases {
		t.Run(
			tt.name,
			func(t *testing.T) {
				op := divideBy(tt.divisor)
				got := op(tt.display)
				if got != tt.expected {
					t.Errorf(
						"divideBy(%d)(%d) = %d, want %d",
						tt.divisor,
						tt.display,
						got,
						tt.expected,
					)
				}
			},
		)
	}
}

func Test_replace(t *testing.T) {
	cases := []struct {
		name     string
		from     int
		to       int
		display  int
		expected int
	}{
		{
			name:     "replace every match",
			from:     1,
			to:       9,
			display:  121,
			expected: 929,
		},
		{
			name:     "no match",
			from:     0,
			to:       5,
			display:  42,
			expected: 42,
		},
		{
			name:     "replace 0",
			from:     0,
			to:       5,
			display:  0,
			expected: 5,
		},
	}

	for _, tt := range cases {
		t.Run(
			tt.name,
			func(t *testing.T) {
				op := replace(tt.from, tt.to)
				got := op(tt.display)
				if got != tt.expected {
					t.Errorf(
						"replace(%d, %d)(%d) = %d, want %d",
						tt.from,
						tt.to,
						tt.display,
						got,
						tt.expected,
					)
				}
			},
		)
	}
}

func Test_oct(t *testing.T) {
	cases := []struct {
		name     string
		display  int
		expected int
	}{
		{
			name:     "single octal digit",
			display:  7,
			expected: 7,
		},
		{
			name:     "first two-digit octal value",
			display:  8,
			expected: 10,
		},
	}

	for _, tt := range cases {
		t.Run(
			tt.name,
			func(t *testing.T) {
				op := oct()
				got := op(tt.display)
				if got != tt.expected {
					t.Errorf(
						"oct()(%d) = %d, want %d",
						tt.display,
						got,
						tt.expected,
					)
				}
			},
		)
	}
}

func Test_backspace(t *testing.T) {
	cases := []struct {
		name     string
		display  int
		expected int
	}{
		{
			name:     "remove rightmost digit",
			display:  42,
			expected: 4,
		},
		{
			name:     "remove only digit",
			display:  9,
			expected: 0,
		},
	}

	for _, tt := range cases {
		t.Run(
			tt.name,
			func(t *testing.T) {
				op := backspace()
				got := op(tt.display)
				if got != tt.expected {
					t.Errorf(
						"backspace()(%d) = %d, want %d",
						tt.display,
						got,
						tt.expected,
					)
				}
			},
		)
	}
}
