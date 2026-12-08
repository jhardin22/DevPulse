package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"unicode/utf8"
)

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("devpulse", flag.ContinueOnError)
	fs.SetOutput(stderr)

	maxCount := fs.Int("max-count", 50, "Maximum commits to load")
	top := fs.Int("top", 0, "Maximum number of top contributors to display (default: all)")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	topSet := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "top" {
			topSet = true
		}
	})

	if topSet && *top < 1 {
		fmt.Fprintln(stderr, "--top must be a positive integer")
		return 2
	}

	if *maxCount < 1 {
		fmt.Fprintln(stderr, "--max-count must be a positive integer")
		return 2
	}

	if fs.NArg() > 1 {
		fmt.Fprintln(stderr, "expected at most one repository")
		return 2
	}

	repoPath := "."
	if fs.NArg() == 1 {
		repoPath = fs.Arg(0)
	}

	repo, err := NewRepository(repoPath)
	if err != nil {
		fmt.Fprintf(stderr, "Repository path error: %v\n", err)
		return 1
	}

	if _, err := ParseGitLog(repo, *maxCount); err != nil {
		fmt.Fprintf(stderr, "Could not load Git log: %v\n", err)
		return 1
	}

	authors, err := AggregateAuthors(repo.Commits)
	if err != nil {
		fmt.Fprintf(stderr, "Could not aggregate author statistics: %v\n", err)
		return 1
	}

	displayed := authors
	if topSet && *top < len(displayed) {
		displayed = displayed[:*top]
	}

	fmt.Fprintf(stdout, "Loaded commits: %d\n", repo.TotalCommits())

	if len(displayed) > 0 {
		authorWidth := utf8.RuneCountInString("Author")
		for _, item := range displayed {
			if width := utf8.RuneCountInString(item.Author); width > authorWidth {
				authorWidth = width
			}
		}

		fmt.Fprintf(stdout, "%-*s %7s %7s\n", authorWidth, "Author", "Commits", "Share")
		for _, item := range displayed {
			share := fmt.Sprintf("%.2f%%", item.SharePercent)
			fmt.Fprintf(stdout, "%-*s %7d %7s\n", authorWidth, item.Author, item.CommitCount, share)
		}
	}

	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
