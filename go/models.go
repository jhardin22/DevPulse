package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Commit represents an immutable Git commit record.
type Commit struct {
	Hash    string
	Author  string
	Date    string
	Message string
}

// NewCommit validates identity fields and returns a new Commit instance.
func NewCommit(hash, author, date, message string) (Commit, error) {
	if hash == "" {
		return Commit{}, errors.New("commit hash must be a non-empty string")
	}
	if author == "" {
		return Commit{}, errors.New("commit author must be a non-empty string")
	}

	return Commit{
		Hash:    hash,
		Author:  author,
		Date:    date,
		Message: message,
	}, nil
}

// Repository represents a local Git repository and its loaded commits
type Repository struct {
	RepoPath string
	Commits  []Commit
}

// NewRepository resolves and validates the given path, returning a new Repository pointer.
func NewRepository(path string) (*Repository, error) {
	if path == "" {
		return nil, errors.New("repository path must be a non-empty string")
	}

	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("resolving repository path: %w", err)
	}

	info, err := os.Stat(absPath)
	if err != nil {
		return nil, fmt.Errorf("checking repository path %q: %w", absPath, err)
	}

	if !info.IsDir() {
		return nil, fmt.Errorf("repository path is not a directory: %s", absPath)
	}

	return &Repository{
		RepoPath: absPath,
		Commits:  make([]Commit, 0),
	}, nil
}

// AddCommit appends a new commit to the repository's commit list.
func (r *Repository) AddCommit(commit Commit) {
	r.Commits = append(r.Commits, commit)
}

// TotalCommits returns the total number of commits in the repository.
func (r *Repository) TotalCommits() int {
	return len(r.Commits)
}

// AuthorStats holds aggregated commit statistics for one author
type AuthorStats struct {
	Author       string
	CommitCount  int
	SharePercent float64
	FirstCommit  string
	LastCommit   string
}

// NewAuthorStats validates and returns author statistics.
func NewAuthorStats(author string, count int, share float64, first, last string) (AuthorStats, error) {
	if author == "" {
		return AuthorStats{}, errors.New("author must be a non-empty string")
	}
	if count < 1 {
		return AuthorStats{}, errors.New("commit count must be positive")
	}
	if !(share >= 0 && share <= 100) {
		return AuthorStats{}, errors.New("share percent must be between 0 and 100")
	}
	if first == "" || last == "" {
		return AuthorStats{}, errors.New("commit timestamps must not be empty")
	}

	return AuthorStats{
		Author:       author,
		CommitCount:  count,
		SharePercent: share,
		FirstCommit:  first,
		LastCommit:   last,
	}, nil
}
