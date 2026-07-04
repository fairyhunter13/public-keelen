package main

import "testing"

func TestReport(t *testing.T) {
	got := report("sample.txt", "The quick brown fox jumps over the lazy dog. The dog barks.")
	want := "=== sample.txt ===\n" +
		"Word count: 12\n" +
		"Average word length: 3.83\n" +
		"Top 5 words:\n" +
		"  1. the (3)\n" +
		"  2. dog (2)\n" +
		"  3. barks (1)\n" +
		"  4. brown (1)\n" +
		"  5. fox (1)\n" +
		"\n"
	if got != want {
		t.Errorf("report mismatch:\n--- got ---\n%q\n--- want ---\n%q", got, want)
	}
}

func TestReportEmpty(t *testing.T) {
	got := report("empty.txt", "")
	want := "=== empty.txt ===\n" +
		"Word count: 0\n" +
		"Average word length: 0.00\n" +
		"Top 5 words: (none)\n" +
		"\n"
	if got != want {
		t.Errorf("empty report mismatch:\n--- got ---\n%q\n--- want ---\n%q", got, want)
	}
}
