package hxhelpers

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestHaveSameLines(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		description string
		s1          string
		s2          string
		matching    bool
	}{
		{
			description: "01 - different byte lengths",
			s1:          "a",
			s2:          "aa",
			matching:    false,
		},
		{
			description: "02 - missing line in second string",
			s1:          "a\nb",
			s2:          "a\nc",
			matching:    false,
		},
		{
			description: "03 - duplicate count mismatch",
			s1:          "a\na\nb",
			s2:          "a\nb\nb",
			matching:    false,
		},
		{
			description: "04 - extra occurrence in second string",
			s1:          "a\nb\nc",
			s2:          "a\nb\nb",
			matching:    false,
		},
		{
			description: "05 - empty versus non-empty",
			s1:          "",
			s2:          "a",
			matching:    false,
		},
		{
			description: "06 - identical empty strings",
			s1:          "",
			s2:          "",
			matching:    true,
		},
		{
			description: "07 - single identical line",
			s1:          "a",
			s2:          "a",
			matching:    true,
		},
		{
			description: "08 - same lines same order",
			s1:          "a\nb\nc",
			s2:          "a\nb\nc",
			matching:    true,
		},
		{
			description: "09 - same lines different order",
			s1:          "a\nb\nc",
			s2:          "c\na\nb",
			matching:    true,
		},
		{
			description: "10 - duplicate lines match",
			s1:          "a\na\nb",
			s2:          "b\na\na",
			matching:    true,
		},
		{
			description: "11 - blank lines match",
			s1:          "a\n\nb",
			s2:          "\nb\na",
			matching:    true,
		},
		{
			description: "12 - trailing empty line preserved",
			s1:          "a\n",
			s2:          "\na",
			matching:    true,
		},
	}

	for _, tc := range testCases {
		t.Run(
			tc.description,
			func(t *testing.T) {
				t.Parallel()

				require.Equal(
					t,
					tc.matching,
					HaveSameLines(tc.s1, tc.s2),
				)
			},
		)
	}
}
