package main

import (
	"testing"
)

func TestCanSubstrRepeatToMakeLine(t *testing.T) {
	cases := []struct {
		name         string
		line, substr string
		expected     bool
	}{
		{"simple", "abcabc", "abc", true},
		{"equal", "abc", "abc", true},
		{"extra letter", "abcd", "abc", false},
		{"not a clean match", "abcabca", "abc", true},
	}

	for _, tc := range cases {
		actual := CanSubstrRepeatToMakeLine(tc.line, tc.substr)
		if actual != tc.expected {
			t.Errorf("got %t, want %t", actual, tc.expected)
		}
	}
}

func TestGetShortestPrintLen(t *testing.T) {
	cases := []struct {
		name     string
		line     string
		expected int
	}{
		{"simple", "abcabcabc", 3},
		{"extra letter", "abcabcab", 3},
		{"all one letter", "aaaaaaaaaa", 1},
		{"whole line", "abcd", 4},
	}

	for _, tc := range cases {
		actual := GetShortestPrintLen(tc.line)
		if actual != tc.expected {
			t.Errorf("got %d, want %d", actual, tc.expected)
		}
	}
}

func TestGetAllPossibleCombos(t *testing.T) {
	cases := []struct {
		name     string
		line     string
		expected int
	}{
		{"simple", "?", 6},
		{"double", "??", 36},
		{"triple", "???", 216},
	}

	for _, tc := range cases {
		actual := GetAllPossibleCombos(tc.line)
		if len(actual) != tc.expected {
			t.Errorf("got %d, want %d", len(actual), tc.expected)
		}
	}
}
