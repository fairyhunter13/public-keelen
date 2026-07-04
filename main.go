package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: wordstats file1.txt [file2.txt ...]")
		os.Exit(2)
	}
	exit := 0
	for _, path := range args {
		data, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "wordstats: %v\n", err)
			exit = 1
			continue
		}
		fmt.Print(report(path, string(data)))
	}
	os.Exit(exit)
}

// report renders the per-file statistics block: a header, the word count,
// the average word length, and the five most frequent words.
func report(path, text string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "=== %s ===\n", path)
	fmt.Fprintf(&b, "Word count: %d\n", WordCount(text))
	fmt.Fprintf(&b, "Average word length: %.2f\n", AverageWordLength(text))
	top := TopWords(text, 5)
	if len(top) == 0 {
		b.WriteString("Top 5 words: (none)\n")
	} else {
		b.WriteString("Top 5 words:\n")
		for i, wf := range top {
			fmt.Fprintf(&b, "  %d. %s (%d)\n", i+1, wf.Word, wf.Count)
		}
	}
	b.WriteString("\n")
	return b.String()
}
