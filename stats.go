package main

import (
	"sort"
	"strings"
	"unicode"
)

// tokenize splits text into lowercase words. A word is a maximal run of
// letters or digits; every other rune (whitespace, punctuation) is a
// separator. Casing is normalised so frequency counts are case-insensitive.
func tokenize(text string) []string {
	fields := strings.FieldsFunc(text, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
	words := make([]string, len(fields))
	for i, f := range fields {
		words[i] = strings.ToLower(f)
	}
	return words
}

// WordCount returns the number of words in text.
func WordCount(text string) int {
	return len(tokenize(text))
}

// AverageWordLength returns the mean length (in runes) of the words in text.
// It returns 0 when text contains no words.
func AverageWordLength(text string) float64 {
	words := tokenize(text)
	if len(words) == 0 {
		return 0
	}
	total := 0
	for _, w := range words {
		total += len([]rune(w))
	}
	return float64(total) / float64(len(words))
}

// WordFreq pairs a word with the number of times it occurs.
type WordFreq struct {
	Word  string
	Count int
}

// TopWords returns up to n of the most frequent words in text, ordered by
// descending count and then alphabetically to break ties (making the result
// deterministic). Fewer than n entries are returned when text has fewer
// distinct words.
func TopWords(text string, n int) []WordFreq {
	counts := map[string]int{}
	for _, w := range tokenize(text) {
		counts[w]++
	}
	freqs := make([]WordFreq, 0, len(counts))
	for w, c := range counts {
		freqs = append(freqs, WordFreq{Word: w, Count: c})
	}
	sort.Slice(freqs, func(i, j int) bool {
		if freqs[i].Count != freqs[j].Count {
			return freqs[i].Count > freqs[j].Count
		}
		return freqs[i].Word < freqs[j].Word
	})
	if n >= 0 && n < len(freqs) {
		freqs = freqs[:n]
	}
	return freqs
}
