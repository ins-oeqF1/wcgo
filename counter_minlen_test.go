package main

import (
	"strings"
	"testing"
)

func TestMinLenFilterOnReader(t *testing.T) {
	counter := NewCounter(4)
	input := strings.NewReader("ssh ssh ssh_config port 22 host")
	if err := CountReader(input, counter); err != nil {
		t.Fatalf("count: %v", err)
	}
	if got := counter.Unique(); got != 3 {
		t.Fatalf("unique = %d, want 3", got)
	}
	if got := counter.Total(); got != 3 {
		t.Fatalf("total = %d, want 3", got)
	}
	top := counter.Top(3)
	if len(top) != 3 || top[0].Word != "host" || top[2].Word != "ssh_config" {
		t.Fatalf("unexpected ranking: %+v", top)
	}
}
