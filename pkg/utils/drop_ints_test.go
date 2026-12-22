package utils

import (
	"reflect"
	"testing"
)

func TestDropInts(t *testing.T) {
	tests := []struct {
		name        string
		inputValues []int
		inputN      int
		wantResult  []int
		wantError   bool
	}{
		{
			name:        "drop zero from elements",
			inputValues: []int{1, 2, 3, 4},
			inputN:      0,
			wantResult:  []int{1, 2, 3, 4},
			wantError:   false,
		},
		{
			name:        "drop some elements",
			inputValues: []int{10, 20, 30, 40, 50},
			inputN:      2,
			wantResult:  []int{30, 40, 50},
			wantError:   false,
		},
		{
			name:        "drop all elements",
			inputValues: []int{5, 6, 7},
			inputN:      3,
			wantResult:  []int{},
			wantError:   false,
		},
		{
			name:        "drop more than slice length",
			inputValues: []int{1, 2},
			inputN:      5,
			wantResult:  []int{},
			wantError:   false,
		},
		{
			name:        "empty slice with zero n",
			inputValues: []int{},
			inputN:      0,
			wantResult:  []int{},
			wantError:   false,
		},
		{
			name:        "nil slice with zero n",
			inputValues: nil,
			inputN:      0,
			wantResult:  nil,
			wantError:   false,
		},
		{
			name:        "negative n should fail",
			inputValues: []int{1, 2, 3},
			inputN:      -1,
			wantResult:  nil,
			wantError:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var inputCopy []int
			if tt.inputValues != nil {
				inputCopy = make([]int, len(tt.inputValues))
				copy(inputCopy, tt.inputValues)
			}

			got, err := DropInts(tt.inputValues, tt.inputN)

			if (err != nil) != tt.wantError {
				t.Errorf("DropInts() error = %v, wantError %v", err, tt.wantError)
				return
			}

			if !reflect.DeepEqual(got, tt.wantResult) {
				t.Errorf("DropInts() = %v, want %v", got, tt.wantResult)
			}

			if !reflect.DeepEqual(tt.inputValues, inputCopy) {
				t.Errorf("DropInts() mutated input values: got %v, original %v", tt.inputValues, inputCopy)
			}
		})
	}
}
