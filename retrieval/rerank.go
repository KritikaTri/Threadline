package retrieval

import (
	"sort"
	"strings"
	"unicode"
)

type scoredMessage struct {
	message SimilarMessage
	score   int
}

// RerankByKeywordOverlap reorders candidates by how many distinct words
// they share with the query (a simple, dependency-free relevance signal),
// breaking ties by the candidates' original (similarity-search) order, and
// returns at most topK results.
func RerankByKeywordOverlap(query string, candidates []SimilarMessage, topK int) []SimilarMessage {
	queryTokens := tokenize(query)
	scored := make([]scoredMessage, len(candidates))
	for i, candidate := range candidates {
		scored[i] = scoredMessage{message: candidate, score: overlapScore(queryTokens, tokenize(candidate.Content))}
	}
	sort.SliceStable(scored, func(i, j int) bool { return scored[i].score > scored[j].score })

	if topK > len(scored) {
		topK = len(scored)
	}
	result := make([]SimilarMessage, topK)
	for i := 0; i < topK; i++ {
		result[i] = scored[i].message
	}
	return result
}

func overlapScore(query, candidate map[string]struct{}) int {
	score := 0
	for token := range query {
		if _, ok := candidate[token]; ok {
			score++
		}
	}
	return score
}

func tokenize(text string) map[string]struct{} {
	words := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	set := make(map[string]struct{}, len(words))
	for _, word := range words {
		set[word] = struct{}{}
	}
	return set
}
