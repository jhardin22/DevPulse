package main

import (
	"fmt"
	"sort"
	"time"
)

// AggregateAuthors summarizes commits by author and sorts the results.
func AggregateAuthors(commits []Commit) ([]AuthorStats, error) {
	type authorGroup struct {
		count     int
		firstTime time.Time
		lastTime  time.Time
		firstDate string
		lastDate  string
	}

	groups := make(map[string]*authorGroup)

	for _, commit := range commits {
		timestamp, err := time.Parse(time.RFC3339, commit.Date)
		if err != nil {
			return nil, fmt.Errorf("invalid commit timestamp %q: %w", commit.Date, err)
		}

		group, exists := groups[commit.Author]
		if !exists {
			groups[commit.Author] = &authorGroup{
				count:     1,
				firstTime: timestamp,
				lastTime:  timestamp,
				firstDate: commit.Date,
				lastDate:  commit.Date,
			}
			continue
		}

		group.count++
		if timestamp.Before(group.firstTime) {
			group.firstTime = timestamp
			group.firstDate = commit.Date
		}
		if timestamp.After(group.lastTime) {
			group.lastTime = timestamp
			group.lastDate = commit.Date
		}
	}

	results := make([]AuthorStats, 0, len(groups))
	for author, group := range groups {
		share := float64(group.count) * 100 / float64(len(commits))
		stats, err := NewAuthorStats(
			author, group.count, share, group.firstDate, group.lastDate,
		)
		if err != nil {
			return nil, fmt.Errorf("invalid author statistics: %w", err)
		}
		results = append(results, stats)
	}

	sort.Slice(results, func(left, right int) bool {
		if results[left].CommitCount != results[right].CommitCount {
			return results[left].CommitCount > results[right].CommitCount
		}
		return results[left].Author < results[right].Author
	})

	return results, nil
}
