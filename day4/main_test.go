package main

import "testing"

func Test_findFewestInstructions(t *testing.T) {
	cases := []struct {
		name     string
		barcodes []string
		expected int
	}{
		{
			name:     "rgbrgbrgbr",
			barcodes: []string{"rgbrgbrgbr"},
			expected: 3,
		},
		{
			name:     "?rv",
			barcodes: []string{"?rv"},
			expected: 2,
		},
		{
			name:     "o??v???y",
			barcodes: []string{"o??v???y"},
			expected: 5,
		},
		{
			name:     "??bg?v??",
			barcodes: []string{"??bg?v??"},
			expected: 4,
		},
		{
			name:     "??b?????",
			barcodes: []string{"??b?????"},
			expected: 1,
		},
		{
			name:     "???",
			barcodes: []string{"???"},
			expected: 1,
		},
		{
			name: "full example",
			barcodes: []string{
				"rgbrgbrgbr",
				"?rv",
				"o??v???y",
				"??bg?v??",
				"??b?????",
				"???",
			},
			expected: 16,
		},
		{
			name:     "rg",
			barcodes: []string{"rg"},
			expected: 2,
		},
	}

	for _, tt := range cases {
		t.Run(
			tt.name,
			func(t *testing.T) {
				got := findFewestInstructions(tt.barcodes)
				if got != tt.expected {
					t.Errorf(
						"findFewestInstructions(%q) = %d, want %d",
						tt.barcodes,
						got,
						tt.expected,
					)
				}
			},
		)
	}
}
