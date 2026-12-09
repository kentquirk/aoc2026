package main

import (
	"testing"
)

func TestValueAt(t *testing.T) {
	data := specs{}
	tests := []struct {
		seed     string
		n        int
		expected int
	}{
		{"abc", 1, int('a')},
		{"abc", 2, int('b')},
		{"abc", 3, int('c')},
		{"abcde", 6, int('a')},
		{"abcde", 60, int('d')},
		{"abcde", 61, int('c')},
		{"abcde", 62, int('e')},
	}
	for _, tt := range tests {
		data.seed = tt.seed
		data.passwordStart = 1
		data.passwordLength = 10
		got := valueAt(tt.n, data)
		if got != tt.expected {
			t.Errorf("valueAt(%d) = %c, expected %c", tt.n, got, tt.expected)
		}
	}
}
