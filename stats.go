package main

import (
	"math"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// WordFreq pairs a normalized word with its number of occurrences.
type WordFreq struct {
	Word  string
	Count int
}

// tokenize is the single shared tokenizer used by all three units. It splits
// text on whitespace, then normalizes each token by lowercasing it and
// stripping every rune that is not a letter or digit. Tokens that are empty
// after stripping (e.g. "--") are dropped. Because WordCount, AverageWordLength
// and TopWords all go through tokenize, "word length" is measured against the
// exact same normalized tokens that frequency counts.
func tokenize(text string) []string {
	fields := strings.Fields(text)
	tokens := make([]string, 0, len(fields))
	for _, f := range fields {
		var b strings.Builder
		for _, r := range strings.ToLower(f) {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				b.WriteRune(r)
			}
		}
		if b.Len() > 0 {
			tokens = append(tokens, b.String())
		}
	}
	return tokens
}

// WordCount returns the total number of words in text after tokenization.
func WordCount(text string) int {
	return len(tokenize(text))
}

// AverageWordLength returns the mean word length in runes across all tokens,
// rounded to exactly two decimal places. Length is measured after the shared
// punctuation-stripping/lowercasing, so "cat." counts as 3, not 4. Returns 0
// when there are no words.
func AverageWordLength(text string) float64 {
	tokens := tokenize(text)
	if len(tokens) == 0 {
		return 0
	}
	total := 0
	for _, t := range tokens {
		total += utf8.RuneCountInString(t)
	}
	avg := float64(total) / float64(len(tokens))
	return math.Round(avg*100) / 100
}

// TopWords returns the n most frequent words, most-frequent first. Frequency is
// case-insensitive and punctuation-stripped (see tokenize). Ties in count are
// broken alphabetically (ascending) so the ordering is stable and
// deterministic. If fewer than n distinct words exist, all of them are
// returned. A negative n returns every distinct word.
func TopWords(text string, n int) []WordFreq {
	counts := map[string]int{}
	for _, t := range tokenize(text) {
		counts[t]++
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
