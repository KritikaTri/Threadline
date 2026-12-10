package retrieval

import "testing"

func TestPositiveIntEnvUsesFallbackWhenUnset(t *testing.T) {
	value, err := positiveIntEnv("RETRIEVAL_TEST_UNSET_VAR", 42)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if value != 42 {
		t.Fatalf("expected fallback 42, got %d", value)
	}
}

func TestPositiveIntEnvRejectsNonPositive(t *testing.T) {
	t.Setenv("RETRIEVAL_TEST_VAR", "0")
	if _, err := positiveIntEnv("RETRIEVAL_TEST_VAR", 42); err == nil {
		t.Fatal("expected error for non-positive value")
	}
}

func TestPositiveIntEnvRejectsNonInteger(t *testing.T) {
	t.Setenv("RETRIEVAL_TEST_VAR", "not-a-number")
	if _, err := positiveIntEnv("RETRIEVAL_TEST_VAR", 42); err == nil {
		t.Fatal("expected error for non-integer value")
	}
}

func TestPositiveIntEnvParsesValid(t *testing.T) {
	t.Setenv("RETRIEVAL_TEST_VAR", "10")
	value, err := positiveIntEnv("RETRIEVAL_TEST_VAR", 42)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if value != 10 {
		t.Fatalf("expected 10, got %d", value)
	}
}
