package retrieval

import "testing"

func TestRerankByKeywordOverlap(t *testing.T) {
	candidates := []SimilarMessage{
		{Content: "the weather is sunny today"},
		{Content: "I love pizza and pasta"},
		{Content: "sunny weather makes me happy"},
	}

	result := RerankByKeywordOverlap("is the weather sunny", candidates, 2)

	if len(result) != 2 {
		t.Fatalf("expected 2 results, got %d", len(result))
	}
	// Both weather-related candidates share more words with the query than the pizza one.
	for _, message := range result {
		if message.Content == "I love pizza and pasta" {
			t.Fatalf("unrelated candidate should not be in top results: %+v", result)
		}
	}
}

func TestRerankByKeywordOverlapTopKLargerThanCandidates(t *testing.T) {
	candidates := []SimilarMessage{{Content: "hello"}}
	result := RerankByKeywordOverlap("hello", candidates, 5)
	if len(result) != 1 {
		t.Fatalf("expected 1 result, got %d", len(result))
	}
}

func TestRerankByKeywordOverlapNoCandidates(t *testing.T) {
	result := RerankByKeywordOverlap("hello", nil, 3)
	if len(result) != 0 {
		t.Fatalf("expected 0 results, got %d", len(result))
	}
}

func TestRerankByKeywordOverlapPreservesOrderOnTie(t *testing.T) {
	candidates := []SimilarMessage{
		{Content: "completely unrelated text"},
		{Content: "more completely unrelated text"},
	}
	result := RerankByKeywordOverlap("nothing in common here", candidates, 2)
	if result[0].Content != candidates[0].Content || result[1].Content != candidates[1].Content {
		t.Fatalf("expected original order preserved on tie, got %+v", result)
	}
}
