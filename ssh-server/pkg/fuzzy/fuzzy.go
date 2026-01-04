package fuzzy

import (
	"sort"
	"strings"
)

// Score returns a similarity score between 0-100 for input vs target.
// It prefers prefix and contains matches before falling back to a
// Levenshtein distance based score for typo tolerance.
func Score(input, target string) int {
	input = strings.ToLower(input)
	target = strings.ToLower(target)

	if input == "" || target == "" {
		if input == target {
			return 100
		}
		return 0
	}

	// Exact prefix match is most relevant.
	if strings.HasPrefix(target, input) {
		return 100
	}

	// Containment still indicates a likely hit.
	if strings.Contains(target, input) {
		return 80
	}

	// Fallback: Levenshtein similarity.
	distance := levenshtein(input, target)
	maxLen := max(len(input), len(target))
	if maxLen == 0 {
		return 0
	}

	similarity := 100 - (distance * 100 / maxLen)
	if similarity < 0 {
		return 0
	}
	return similarity
}

// Match returns all candidates that score above threshold, sorted by score
// descending. Threshold is inclusive (>=).
func Match(input string, candidates []string, threshold int) []string {
	type scored struct {
		value string
		score int
	}

	var hits []scored
	for _, c := range candidates {
		score := Score(input, c)
		if score >= threshold {
			hits = append(hits, scored{value: c, score: score})
		}
	}

	sort.Slice(hits, func(i, j int) bool {
		if hits[i].score == hits[j].score {
			return hits[i].value < hits[j].value
		}
		return hits[i].score > hits[j].score
	})

	out := make([]string, len(hits))
	for i, h := range hits {
		out[i] = h.value
	}
	return out
}

// levenshtein computes the Levenshtein distance between two strings.
func levenshtein(a, b string) int {
	la := len(a)
	lb := len(b)

	if la == 0 {
		return lb
	}
	if lb == 0 {
		return la
	}

	// Use two rows to keep memory small.
	prev := make([]int, lb+1)
	curr := make([]int, lb+1)

	for j := 0; j <= lb; j++ {
		prev[j] = j
	}

	for i := 1; i <= la; i++ {
		curr[0] = i
		for j := 1; j <= lb; j++ {
			cost := 0
			if a[i-1] != b[j-1] {
				cost = 1
			}

			del := prev[j] + 1
			ins := curr[j-1] + 1
			sub := prev[j-1] + cost

			curr[j] = min(del, min(ins, sub))
		}
		prev, curr = curr, prev
	}

	return prev[lb]
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
