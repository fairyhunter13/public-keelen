# wordstats

A small command-line tool that reports word statistics for one or more text
files. For **each** file you pass, it prints:

- **Word count** — the number of words in the file.
- **Average word length** — the mean length (in characters) of those words.
- **Top 5 words** — the five most frequent words with their counts.

A "word" is a maximal run of letters or digits; whitespace and punctuation are
treated as separators. Counting is case-insensitive, so `The` and `the` are the
same word.

## Usage

```
wordstats file1.txt file2.txt ...
```

Each file argument produces its own report block (headed by the file name), so
you can process several files in one command. If a file cannot be read,
`wordstats` prints an error for that file to stderr and continues with the rest.

### Run without building

Use `go run .` to compile and run in one step:

```
go run . sample.txt
```

Pass multiple files the same way:

```
go run . intro.txt chapter1.txt notes.txt
```

### Build and run a binary

Compile a standalone `wordstats` binary, then run it:

```
go build -o wordstats .
./wordstats sample.txt
```

The binary takes the same arguments as `go run .`:

```
./wordstats intro.txt chapter1.txt notes.txt
```

## Example

Given a file `sample.txt` containing:

```
The quick brown fox jumps over the lazy dog. The dog barks.
```

running:

```
go run . sample.txt
```

prints:

```
=== sample.txt ===
Word count: 12
Average word length: 3.83
Top 5 words:
  1. the (3)
  2. dog (2)
  3. barks (1)
  4. brown (1)
  5. fox (1)
```

Reading the report:

- **`=== sample.txt ===`** — the header naming the file this block describes.
- **`Word count: 12`** — the file has 12 words.
- **`Average word length: 3.83`** — those words average 3.83 characters each.
- **`Top 5 words:`** — the most frequent words, most common first. Ties are
  broken alphabetically (`barks`, `brown`, `fox` each appear once). Files with
  fewer than five distinct words list only what they have; an empty file shows
  `Top 5 words: (none)`.

When you pass more than one file, a report block like the one above is printed
for each, in the order the files are given.

```
=== intro.txt ===
Word count: 42
...

=== chapter1.txt ===
Word count: 118
...
```
