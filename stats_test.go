package main

import (
	"reflect"
	"testing"
)

func TestWordCount(t *testing.T) {
	// 5 whitespace-delimited tokens, one carrying trailing punctuation.
	if got := WordCount("the cat sat on mat."); got != 5 {
		t.Fatalf("WordCount = %d, want 5", got)
	}
}

func TestWordCountDropsPunctuationOnlyTokens(t *testing.T) {
	// "--" strips to empty and must not be counted as a word.
	if got := WordCount("hello -- world"); got != 2 {
		t.Fatalf("WordCount = %d, want 2", got)
	}
}

func TestAverageWordLength(t *testing.T) {
	// tokens hello(5) world(5) foo(3) -> 13/3 = 4.3333... -> 4.33
	if got := AverageWordLength("hello world foo"); got != 4.33 {
		t.Fatalf("AverageWordLength = %v, want 4.33", got)
	}
}

func TestAverageWordLengthStripsPunctuationBeforeMeasuring(t *testing.T) {
	// "cat." must measure as 3, not 4: the punctuation is stripped before the
	// length is taken. tokens cat(3) dog(3) -> 3.00.
	if got := AverageWordLength("cat. dog"); got != 3.00 {
		t.Fatalf("AverageWordLength = %v, want 3.00", got)
	}
}

func TestAverageWordLengthEmpty(t *testing.T) {
	if got := AverageWordLength("   ... "); got != 0 {
		t.Fatalf("AverageWordLength = %v, want 0", got)
	}
}

func TestTopWordsCaseInsensitiveAndPunctuationStripped(t *testing.T) {
	got := TopWords("The the, THE! dog.", 5)
	want := []WordFreq{
		{Word: "the", Count: 3},
		{Word: "dog", Count: 1},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("TopWords = %+v, want %+v", got, want)
	}
}

func TestTopWordsLimitsToNAndBreaksTiesAlphabetically(t *testing.T) {
	// counts: a:3 b:3 c:2 d:1 e:1 f:1. Top 5 by count desc, ties alpha asc.
	got := TopWords("a b c d e f a a b b c", 5)
	want := []WordFreq{
		{Word: "a", Count: 3},
		{Word: "b", Count: 3},
		{Word: "c", Count: 2},
		{Word: "d", Count: 1},
		{Word: "e", Count: 1},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("TopWords = %+v, want %+v", got, want)
	}
}
