package main

import (
	"math"
	"reflect"
	"testing"
)

func TestAggregateAuthorsEmpty(t *testing.T) {
	stats, err := AggregateAuthors(nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(stats) != 0 {
		t.Errorf("got %d authors; want 0", len(stats))
	}
}

func TestAggregateAuthorsCountsAndTimezoneOrder(t *testing.T) {
	commits := []Commit{
		{Hash: "1", Author: "Alex", Date: "2026-01-01T09:00:00+00:00"},
		{Hash: "2", Author: "Zoe", Date: "2026-01-02T00:00:00+00:00"},
		{Hash: "3", Author: "Alex", Date: "2026-01-01T10:00:00+02:00"},
		{Hash: "4", Author: "Bob", Date: "2026-01-03T00:00:00+00:00"},
	}

	stats, err := AggregateAuthors(commits)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := []AuthorStats{
		{"Alex", 2, 50, "2026-01-01T10:00:00+02:00", "2026-01-01T09:00:00+00:00"},
		{"Bob", 1, 25, "2026-01-03T00:00:00+00:00", "2026-01-03T00:00:00+00:00"},
		{"Zoe", 1, 25, "2026-01-02T00:00:00+00:00", "2026-01-02T00:00:00+00:00"},
	}
	if !reflect.DeepEqual(stats, want) {
		t.Errorf("got %+v; want %+v", stats, want)
	}
}

func TestAggregateAuthorsRejectsInvalidTimestamps(t *testing.T) {
	for _, timestamp := range []string{"", "not-a-date", "2026-01-01T10:00:00"} {
		t.Run(timestamp, func(t *testing.T) {
			commits := []Commit{{
				Hash:   "1",
				Author: "Alex",
				Date:   timestamp,
			}}
			if _, err := AggregateAuthors(commits); err == nil {
				t.Error("expected an error, got nil")
			}
		})
	}
}

func TestAggregateAuthorsSortsByCountThenCaseSensitiveName(t *testing.T) {
	date := "2026-01-01T00:00:00+00:00"
	commits := []Commit{
		{Author: "alex", Date: date},
		{Author: "Zoe", Date: date},
		{Author: "Alex", Date: date},
		{Author: "Zoe", Date: date},
	}

	stats, err := AggregateAuthors(commits)
	if err != nil {
		t.Fatalf("expected error: %v", err)
	}
	if len(stats) != 3 {
		t.Fatalf("got %d authors; want 3", len(stats))
	}

	names := []string{stats[0].Author, stats[1].Author, stats[2].Author}
	if !reflect.DeepEqual(names, []string{"Zoe", "Alex", "alex"}) {
		t.Errorf("unexpected author order: %v", names)
	}
}

func TestAggregateAuthorsFractionalShares(t *testing.T) {
	date := "2026-01-01T00:00:00+00:00"
	commits := []Commit{
		{Author: "Alex", Date: date},
		{Author: "Alex", Date: date},
		{Author: "Bob", Date: date},
	}

	stats, err := AggregateAuthors(commits)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(stats) != 2 {
		t.Fatalf("got %d authors; want 2", len(stats))
	}
	if math.Abs(stats[0].SharePercent-200.0/3) > 1e-9 ||
		math.Abs(stats[1].SharePercent-100.0/3) > 1e-9 {
		t.Errorf("unexpected shares: %v", stats)
	}
}

func TestAggregateAuthorsSingleAuthor(t *testing.T) {
	date := "2026-01-01T10:00:00+00:00"
	stats, err := AggregateAuthors([]Commit{{Author: "Alex", Date: date}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(stats) != 1 {
		t.Fatalf("got %d authors; want 1", len(stats))
	}
	if stats[0].CommitCount != 1 || stats[0].SharePercent != 100 ||
		stats[0].FirstCommit != date || stats[0].LastCommit != date {
		t.Errorf("unexpected stats: %+v", stats[0])
	}
}
