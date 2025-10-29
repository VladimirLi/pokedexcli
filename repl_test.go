package main

import "testing"

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "Hello World",
			expected: []string{"hello", "world"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("\nExpecting length: %d\nActual length: %d", len(c.expected), len(actual))
		}
		for i, actualWord := range actual {
			expectedWord := c.expected[i]
			if actualWord != expectedWord {
				t.Errorf("\nExpecting: %s\nActual: %s", expectedWord, actualWord)
			}
		}
	}

}
