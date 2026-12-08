package main

import (
	"math"
	"testing"
)

func TestNewAuthorStats(t *testing.T) {
	first := "2026-01-01T10:00:00+00:00"
	last := "2026-01-02T10:00:00+00:00"

	for _, share := range []float64{0, 50, 100} {
		stats, err := NewAuthorStats("Alex", 2, share, first, last)
		if err != nil {
			t.Fatalf("share %v: unexpected error: %v", share, err)
		}

		want := AuthorStats{
			Author:       "Alex",
			CommitCount:  2,
			SharePercent: share,
			FirstCommit:  first,
			LastCommit:   last,
		}
		if stats != want {
			t.Errorf("got %+v; want %+v", stats, want)
		}
	}
}

func TestNewAuthorStatsRejectsInvalidFields(t *testing.T) {
	first := "2026-01-01T10:00:00+00:00"
	last := "2026-01-02T10:00:00+00:00"

	tests := []struct {
		name   string
		author string
		count  int
		share  float64
		first  string
		last   string
	}{
		{"empty author", "", 1, 50, first, last},
		{"zero count", "Alex", 0, 50, first, last},
		{"negative count", "Alex", -1, 50, first, last},
		{"negative share", "Alex", 1, -0.1, first, last},
		{"share above 100", "Alex", 1, 100.1, first, last},
		{"NaN share", "Alex", 1, math.NaN(), first, last},
		{"infinite share", "Alex", 1, math.Inf(1), first, last},
		{"empty first", "Alex", 1, 50, "", last},
		{"empty last", "Alex", 1, 50, first, ""},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := NewAuthorStats(
				test.author,
				test.count,
				test.share,
				test.first,
				test.last,
			)
			if err == nil {
				t.Error("expected an error, got nil")
			}
		})
	}
}
