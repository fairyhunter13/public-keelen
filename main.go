package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: wordstats file1.txt [file2.txt ...]")
		os.Exit(2)
	}
	for _, path := range args {
		report(os.Stdout, path)
	}
}

// report reads one file and writes a single labeled report block for it. Each
// file is processed independently: a read error is reported for that file and
// processing continues to the next file rather than aborting the whole run.
func report(w io.Writer, path string) {
	fmt.Fprintf(w, "== %s ==\n", path)
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(w, "error: %v\n\n", err)
		return
	}
	text := string(data)
	fmt.Fprintf(w, "Total words: %d\n", WordCount(text))
	fmt.Fprintf(w, "Average word length: %.2f\n", AverageWordLength(text))
	fmt.Fprintln(w, "Top 5 words:")
	top := TopWords(text, 5)
	if len(top) == 0 {
		fmt.Fprintln(w, "  (none)")
	}
	for _, wf := range top {
		fmt.Fprintf(w, "  %s: %d\n", wf.Word, wf.Count)
	}
	fmt.Fprintln(w)
}
