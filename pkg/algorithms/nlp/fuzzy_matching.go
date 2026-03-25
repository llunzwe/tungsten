package nlp

import (
	"math"
	"strings"
)

// FuzzyMatching implements fuzzy string matching algorithms
type FuzzyMatching struct {
	Threshold float64
}

// MatchResult represents fuzzy match result
type MatchResult struct {
	Score      float64
	Distance   int
	Similarity float64
	Matched    bool
}

// NewFuzzyMatching creates a new fuzzy matcher
func NewFuzzyMatching(threshold float64) *FuzzyMatching {
	if threshold <= 0 {
		threshold = 0.7
	}
	return &FuzzyMatching{
		Threshold: threshold,
	}
}

// Levenshtein calculates Levenshtein distance
func (fm *FuzzyMatching) Levenshtein(s1, s2 string) int {
	s1 = strings.ToLower(s1)
	s2 = strings.ToLower(s2)

	m, n := len(s1), len(s2)
	dp := make([][]int, m+1)
	for i := range dp {
		dp[i] = make([]int, n+1)
	}

	// Initialize
	for i := 0; i <= m; i++ {
		dp[i][0] = i
	}
	for j := 0; j <= n; j++ {
		dp[0][j] = j
	}

	// Fill matrix
	for i := 1; i <= m; i++ {
		for j := 1; j <= n; j++ {
			if s1[i-1] == s2[j-1] {
				dp[i][j] = dp[i-1][j-1]
			} else {
				dp[i][j] = 1 + min3(dp[i-1][j], dp[i][j-1], dp[i-1][j-1])
			}
		}
	}

	return dp[m][n]
}

// Jaro calculates Jaro similarity
func (fm *FuzzyMatching) Jaro(s1, s2 string) float64 {
	s1 = strings.ToLower(s1)
	s2 = strings.ToLower(s2)

	if s1 == s2 {
		return 1.0
	}

	matchWindow := int(math.Max(float64(len(s1)), float64(len(s2)))/2.0) - 1
	if matchWindow < 0 {
		matchWindow = 0
	}

	s1Matches := make([]bool, len(s1))
	s2Matches := make([]bool, len(s2))

	matches := 0
	transpositions := 0

	// Find matches
	for i := 0; i < len(s1); i++ {
		start := max(0, i-matchWindow)
		end := min(i+matchWindow+1, len(s2))

		for j := start; j < end; j++ {
			if s2Matches[j] || s1[i] != s2[j] {
				continue
			}
			s1Matches[i] = true
			s2Matches[j] = true
			matches++
			break
		}
	}

	if matches == 0 {
		return 0.0
	}

	// Count transpositions
	k := 0
	for i := 0; i < len(s1); i++ {
		if !s1Matches[i] {
			continue
		}
		for !s2Matches[k] {
			k++
		}
		if s1[i] != s2[k] {
			transpositions++
		}
		k++
	}

	jaro := (float64(matches)/float64(len(s1)) +
		float64(matches)/float64(len(s2)) +
		float64(matches-transpositions/2)/float64(matches)) / 3.0

	return jaro
}

// JaroWinkler calculates Jaro-Winkler similarity
func (fm *FuzzyMatching) JaroWinkler(s1, s2 string) float64 {
	jaro := fm.Jaro(s1, s2)

	// Calculate common prefix length (max 4)
	prefixLen := 0
	maxPrefix := min(4, min(len(s1), len(s2)))
	for i := 0; i < maxPrefix; i++ {
		if s1[i] == s2[i] {
			prefixLen++
		} else {
			break
		}
	}

	winkler := jaro + 0.1*float64(prefixLen)*(1.0-jaro)
	return math.Min(1.0, winkler)
}

// Match performs fuzzy matching
func (fm *FuzzyMatching) Match(s1, s2 string) *MatchResult {
	// Calculate multiple metrics
	levenshtein := fm.Levenshtein(s1, s2)
	jaroWinkler := fm.JaroWinkler(s1, s2)

	// Normalize Levenshtein to similarity
	maxLen := math.Max(float64(len(s1)), float64(len(s2)))
	levenshteinSim := 0.0
	if maxLen > 0 {
		levenshteinSim = 1.0 - float64(levenshtein)/maxLen
	}

	// Combined score (weighted average)
	score := 0.7*jaroWinkler + 0.3*levenshteinSim
	similarity := (jaroWinkler + levenshteinSim) / 2.0

	return &MatchResult{
		Score:      score,
		Distance:   levenshtein,
		Similarity: similarity,
		Matched:    similarity >= fm.Threshold,
	}
}

// Helper functions

func min3(a, b, c int) int {
	if a < b {
		if a < c {
			return a
		}
		return c
	}
	if b < c {
		return b
	}
	return c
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

