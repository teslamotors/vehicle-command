package main

import "testing"

func TestRunHelp(t *testing.T) {
	tests := []struct {
		args []string
		want int
	}{
		{nil, 0},
		{[]string{"product-info"}, 0},
		{[]string{"unknown-command"}, 1},
	}
	for _, test := range tests {
		if got := runHelp(test.args); got != test.want {
			t.Errorf("runHelp(%q) returned %d, want %d", test.args, got, test.want)
		}
	}
}
