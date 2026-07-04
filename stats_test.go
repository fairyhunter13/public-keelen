package main

import (
	"math"
	"reflect"
	"testing"
)

const sample = "The quick brown fox jumps over the lazy dog. The dog barks."

func TestWordCount(t *testing.T) {
	if got := WordCount(sample); got != 12 {
		t.Errorf("WordCount = %d, want 12", got)
	}
	if got := WordCount(""); got != 0 {
		t.Errorf("WordCount(\"\") = %d, want 0", got)
	}
	// Punctuation and casing must not create extra words: a naive
	// strings.Fields would count "hello," and "HELLO!" separately.
	if got := WordCount("hello, HELLO! world"); got != 3 {
		t.Errorf("WordCount(punct) = %d, want 3", got)
	}
}

func TestAverageWordLength(t *testing.T) {
	// 46 letters across 12 words = 3.8333...
	if got := AverageWordLength(sample); math.Abs(got-46.0/12.0) > 1e-9 {
		t.Errorf("AverageWordLength = %v, want ~3.8333", got)
	}
	if got := AverageWordLength(""); got != 0 {
		t.Errorf("AverageWordLength(\"\") = %v, want 0", got)
	}
}

func TestTopWords(t *testing.T) {
	got := TopWords(sample, 5)
	want := []WordFreq{
		{"the", 3},
		{"dog", 2},
		{"barks", 1},
		{"brown", 1},
		{"fox", 1},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("TopWords = %v, want %v", got, want)
	}
	// Case-insensitive aggregation: "hello" occurs twice.
	if got := TopWords("hello, HELLO! world", 5); !reflect.DeepEqual(got, []WordFreq{{"hello", 2}, {"world", 1}}) {
		t.Errorf("TopWords(case) = %v, want [{hello 2} {world 1}]", got)
	}
	if got := TopWords("", 5); len(got) != 0 {
		t.Errorf("TopWords(\"\") = %v, want empty", got)
	}
}
