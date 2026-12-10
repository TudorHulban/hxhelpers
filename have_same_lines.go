package hxhelpers

import "strings"

// HaveSameLines checks if two multiline strings contain the exact same lines,
// regardless of order. It treats them as multisets (duplicate lines must match).
func HaveSameLines(s1, s2 string) bool {
	// O(1) early exit: If the total byte length differs, they cannot contain
	// the exact same multiset of lines.
	if len(s1) != len(s2) {
		return false
	}

	// Use a map to count occurrences.
	// Note: This will allocate string keys for the map. See notes below for
	// how to push this to true zero-allocation if needed.
	counts := make(map[string]int)

	// Walk string 1 and count lines
	for {
		line, rest, found := strings.Cut(s1, "\n")
		counts[line]++

		if !found {
			break
		}

		s1 = rest
	}

	// Walk string 2, decrementing counts.
	// If a line is not in the map or count drops below 0, they do not match.
	for {
		line, rest, found := strings.Cut(s2, "\n")
		if counts[line] == 0 {
			return false
		}

		counts[line]--

		if !found {
			break
		}

		s2 = rest
	}

	// Final verification: ensure all counts returned to exactly 0
	for _, remainings := range counts {
		if remainings != 0 {
			return false
		}
	}

	return true
}
