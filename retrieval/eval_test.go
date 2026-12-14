package retrieval

import (
	"math"
	"sort"
	"testing"
)

// evalDoc is a labeled past-message fixture used by the retrieval eval below.
type evalDoc struct {
	content string
}

// TestRetrievalEvalHitAtKAndMRR computes Hit@K and MRR for the real
// RerankByKeywordOverlap step against a small, hand-labeled fixture
// (query -> relevant past messages), so retrieval quality has a concrete,
// reproducible number and regressions are caught in CI (go test ./...)
// without needing a live Gemini/Weaviate connection.
//
// The similarity-search stage (normally Weaviate, searching Gemini
// embeddings) is stood in for here by a deterministic bag-of-words cosine
// similarity over the fixture corpus, since neither is available offline;
// RerankByKeywordOverlap, the actual production code under test, then runs
// unmodified on top of those candidates, exactly as in Retriever.BuildContext.
func TestRetrievalEvalHitAtKAndMRR(t *testing.T) {
	corpus := []evalDoc{
		{"my rent payment is due on the first of the month"},
		{"the landlord said rent increases again next year"},
		{"we ordered pepperoni pizza for dinner last night"},
		{"the pizza place downtown has great deals on tuesdays"},
		{"the project deadline got pushed to friday"},
		{"I need to finish the report before the deadline"},
		{"we are planning a vacation to the mountains in july"},
		{"booked flights for our beach vacation next month"},
		{"it has been raining all week here"},
		{"sunny skies are expected for the weekend"},
		{"my cat knocked a glass off the table"},
		{"I finally fixed the leaking kitchen faucet"},
	}

	cases := []struct {
		query    string
		relevant map[string]bool
	}{
		{"when is my rent due", map[string]bool{corpus[0].content: true, corpus[1].content: true}},
		{"what pizza did we get", map[string]bool{corpus[2].content: true, corpus[3].content: true}},
		{"when is the project deadline", map[string]bool{corpus[4].content: true, corpus[5].content: true}},
		{"tell me about our vacation plans", map[string]bool{corpus[6].content: true, corpus[7].content: true}},
		{"how is the weather this week", map[string]bool{corpus[8].content: true, corpus[9].content: true}},
	}

	var hits int
	var reciprocalRankSum float64
	for _, evalCase := range cases {
		candidates := searchSimilarFixture(evalCase.query, corpus, candidateCount)
		topMatches := RerankByKeywordOverlap(evalCase.query, candidates, contextCount)

		rank := 0
		for i, match := range topMatches {
			if evalCase.relevant[match.Content] {
				rank = i + 1
				break
			}
		}
		if rank > 0 {
			hits++
			reciprocalRankSum += 1 / float64(rank)
		}
	}

	hitAtK := float64(hits) / float64(len(cases))
	mrr := reciprocalRankSum / float64(len(cases))
	t.Logf("retrieval eval: Hit@%d=%.2f MRR=%.2f over %d queries", contextCount, hitAtK, mrr, len(cases))

	if hitAtK < 0.8 {
		t.Errorf("Hit@%d regressed: got %.2f, want >= 0.80", contextCount, hitAtK)
	}
	if mrr < 0.6 {
		t.Errorf("MRR regressed: got %.2f, want >= 0.60", mrr)
	}
}

// searchSimilarFixture stands in for Store.SearchSimilar: it ranks every
// corpus doc against the query by bag-of-words cosine similarity (a
// deterministic, offline proxy for a real embedding + ANN search) and
// returns the topN as SimilarMessage candidates, matching what Retriever
// passes into RerankByKeywordOverlap.
func searchSimilarFixture(query string, corpus []evalDoc, topN int) []SimilarMessage {
	queryTokens := tokenize(query)
	type scored struct {
		content    string
		similarity float64
	}
	scoredDocs := make([]scored, len(corpus))
	for i, d := range corpus {
		scoredDocs[i] = scored{content: d.content, similarity: cosineOverlap(queryTokens, tokenize(d.content))}
	}
	sort.SliceStable(scoredDocs, func(i, j int) bool { return scoredDocs[i].similarity > scoredDocs[j].similarity })

	if topN > len(scoredDocs) {
		topN = len(scoredDocs)
	}
	result := make([]SimilarMessage, topN)
	for i := 0; i < topN; i++ {
		result[i] = SimilarMessage{Content: scoredDocs[i].content, Certainty: scoredDocs[i].similarity}
	}
	return result
}

// cosineOverlap is cosine similarity between two binary bag-of-words
// vectors, expressed directly over token sets to avoid building dense
// vectors for this small fixture.
func cosineOverlap(a, b map[string]struct{}) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	shared := 0
	for token := range a {
		if _, ok := b[token]; ok {
			shared++
		}
	}
	return float64(shared) / math.Sqrt(float64(len(a))*float64(len(b)))
}
