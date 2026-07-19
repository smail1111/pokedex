package main

import "testing"

func TestCleanInput(t *testing.T) {

	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "HELLO    ",
			expected: []string{"hello"},
		},
		{
			input:    "     WORLD",
			expected: []string{"world"},
		},
		{
			input:    "h E l L o W o R l D",
			expected: []string{"h", "e", "l", "l", "o", "w", "o", "r", "l", "d"},
		},
	}

	for n, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("Test #%d Failed:\nExpected: %d | Actual: %d",
				n+1, len(c.expected), len(actual))
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("Test #%d Failed:\nExpected: %s  Actual: %s",
					n+1, expectedWord, word)
			}
		}
	}
}
