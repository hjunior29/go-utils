package utils

import (
	"testing"
)

func TestMeanInts(t *testing.T) {
	tests := []struct {
		name    string
		input   []int
		expMean float64
		expErr  bool
	}{
		{
			name:    "empty slice",
			input:   []int{},
			expMean: 0,
			expErr:  true,
		},
		{
			name:    "single element",
			input:   []int{5},
			expMean: 5.0,
			expErr:  false,
		},
		{
			name:    "positive integers exact mean",
			input:   []int{2, 4, 6, 8},
			expMean: 5.0,
			expErr:  false,
		},
		{
			name:    "mixed positive and negative",
			input:   []int{-10, 0, 10},
			expMean: 0.0,
			expErr:  false,
		},
		{
			name:    "fractional mean result",
			input:   []int{1, 2},
			expMean: 1.5,
			expErr:  false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mean, err := MeanInts(tc.input)
			if tc.expErr && err == nil {
				t.Fatalf("expected error but got nil")
			}
			if !tc.expErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !tc.expErr && mean != tc.expMean {
				t.Errorf("expected mean %f, got %f", tc.expMean, mean)
			}
		})
	}
}
