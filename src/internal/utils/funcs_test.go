package utils

import (
	"reflect"
	"testing"
)

//--------------------------------------------------------------------------------------|

func TestParseYear(t *testing.T) {
	tests := []struct {
		input    string
		expected int
	}{
		{"01-01-2020", 2020},
		{"12-12-1999", 1999},
		{"invalid", 0},
		{"01-01-20", 20},
		{"01-2020", 2020},
	}

	for _, test := range tests {
		if got := ParseYear(test.input); got != test.expected {
			t.Errorf("ParseYear(%q) = %d; want %d", test.input, got, test.expected)
		}
	}
}

//--------------------------------------------------------------------------------------|

func TestFormatLocation(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"seattle-washington-usa", "Seattle, Washington, Usa"},
		{"new_york-usa", "New York, Usa"},
		{"paris-france", "Paris, France"},
		{"singleword", "Singleword"},
	}

	for _, test := range tests {
		if got := FormatLocation(test.input); got != test.expected {
			t.Errorf("FormatLocation(%q) = %q; want %q", test.input, got, test.expected)
		}
	}
}

//--------------------------------------------------------------------------------------|

func TestSeq(t *testing.T) {
	tests := []struct {
		start, end int
		expected   []int
	}{
		{1, 3, []int{1, 2, 3}},
		{1, 1, []int{1}},
		{5, 2, nil},
	}

	for _, test := range tests {
		got := Seq(test.start, test.end)
		if len(got) == 0 && len(test.expected) == 0 {
			continue
		}
		if !reflect.DeepEqual(got, test.expected) {
			t.Errorf("Seq(%d, %d) = %v; want %v", test.start, test.end, got, test.expected)
		}
	}
}
