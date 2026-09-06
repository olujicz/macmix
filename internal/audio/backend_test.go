package audio

import "testing"

func TestClampPercent(t *testing.T) {
	tests := []struct {
		input int
		want  int
	}{
		{input: -5, want: 0},
		{input: 0, want: 0},
		{input: 45, want: 45},
		{input: 100, want: 100},
		{input: 105, want: 100},
	}

	for _, test := range tests {
		if got := ClampPercent(test.input); got != test.want {
			t.Errorf("ClampPercent(%d) = %d, want %d", test.input, got, test.want)
		}
	}
}
