package main

import (
	"bufio"
	"io"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// WordCount pairs a normalized word with the number of times it was seen.
type WordCount struct {
	Word  string
	Count int
}

// Counter tallies normalized words from one or more readers.
type Counter struct {
	counts map[string]int
	total  int
	minLen int
}

// NewCounter returns a Counter that ignores words shorter than minLen runes.
func NewCounter(minLen int) *Counter {
	if minLen < 1 {
		minLen = 1
	}
	return &Counter{counts: make(map[string]int), minLen: minLen}
}

// Add normalizes one raw token and records it when it is long enough.
func (c *Counter) Add(token string) bool {
	word := normalize(token)
	if word == "" || utf8.RuneCountInString(word) < c.minLen {
		return false
	}
	c.counts[word]++
	c.total++
	return true
}

// Total reports how many words were accepted.
func (c *Counter) Total() int {
	return c.total
}

// Unique reports how many distinct words were accepted.
func (c *Counter) Unique() int {
	return len(c.counts)
}

// Top returns at most n words, ordered by count and then alphabetically.
// A limit of zero or less returns every word.
func (c *Counter) Top(n int) []WordCount {
	ranked := make([]WordCount, 0, len(c.counts))
	for word, count := range c.counts {
		ranked = append(ranked, WordCount{Word: word, Count: count})
	}
	sort.Slice(ranked, func(i, j int) bool {
		if ranked[i].Count != ranked[j].Count {
			return ranked[i].Count > ranked[j].Count
		}
		return ranked[i].Word < ranked[j].Word
	})
	if n > 0 && n < len(ranked) {
		ranked = ranked[:n]
	}
	return ranked
}

// normalize lowercases a token and trims surrounding punctuation.
func normalize(token string) string {
	trimmed := strings.TrimFunc(token, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	return strings.ToLower(trimmed)
}

// CountReader scans r with bufio.ScanWords and feeds every token to c.
func CountReader(r io.Reader, c *Counter) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	scanner.Split(bufio.ScanWords)
	for scanner.Scan() {
		c.Add(scanner.Text())
	}
	return scanner.Err()
}
