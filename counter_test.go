package main

import (
	"strings"
	"testing"
)

func TestNormalize(t *testing.T) {
	cases := map[string]string{
		"Host":         "host",
		"(web1),":      "web1",
		"IdentityFile": "identityfile",
		"...":          "",
		"22":           "22",
	}
	for input, want := range cases {
		if got := normalize(input); got != want {
			t.Errorf("normalize(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestCounterSkipsShortWords(t *testing.T) {
	counter := NewCounter(3)
	counter.Add("an")
	counter.Add("ssh")
	counter.Add("ssh")
	if counter.Total() != 2 {
		t.Fatalf("total = %d, want 2", counter.Total())
	}
	if counter.Unique() != 1 {
		t.Fatalf("unique = %d, want 1", counter.Unique())
	}
}

func TestTopOrdersByCountThenWord(t *testing.T) {
	counter := NewCounter(1)
	for _, word := range []string{"beta", "beta", "alpha", "alpha", "gamma"} {
		counter.Add(word)
	}
	top := counter.Top(2)
	if len(top) != 2 {
		t.Fatalf("len = %d, want 2", len(top))
	}
	if top[0].Word != "alpha" || top[1].Word != "beta" {
		t.Fatalf("unexpected order: %+v", top)
	}
}

func TestTopZeroReturnsEveryWord(t *testing.T) {
	counter := NewCounter(1)
	for _, word := range []string{"port", "host", "user"} {
		counter.Add(word)
	}
	if got := len(counter.Top(0)); got != 3 {
		t.Fatalf("len = %d, want 3", got)
	}
}

func TestCountReaderTally(t *testing.T) {
	const config = "Host web1\n  HostName web1.internal\n  Port 22\n  Host web2\n"
	counter := NewCounter(1)
	if err := CountReader(strings.NewReader(config), counter); err != nil {
		t.Fatalf("count: %v", err)
	}
	if counter.Unique() != 7 {
		t.Fatalf("unique = %d, want 7", counter.Unique())
	}
	if counter.Total() != 8 {
		t.Fatalf("total = %d, want 8", counter.Total())
	}
	top := counter.Top(1)
	if len(top) != 1 || top[0].Word != "host" || top[0].Count != 2 {
		t.Fatalf("unexpected top word: %+v", top)
	}
}
