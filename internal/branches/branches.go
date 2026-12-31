// Package branches reads the branch names of a git repo and finds Linear issues in them.
package branches

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Branch is a branch that exists, or one that a merge commit still names.
type Branch struct {
	Name   string
	Exists bool
	time   int64
}

var (
	issueID      = regexp.MustCompile(`(?:^|/)([A-Za-z][A-Za-z0-9]{0,6}-[1-9][0-9]{0,8})(?:[-_/]|$)`) // Linear rejects other forms
	mergeSubject = regexp.MustCompile(`^Merge pull request #[0-9]+ from [^/\s]+/(\S+)$`)
	attempt      = regexp.MustCompile(`^(.*(?:-|-v|round|[0-9]dot))([0-9]{1,4})$`)
	onlyIssueID  = regexp.MustCompile(`(?:^|/)[A-Za-z][A-Za-z0-9]*-[0-9]+$`)
)

// IssueID returns the issue in a branch name, such as LB-4, or an empty string.
func IssueID(branch string) string {
	match := issueID.FindStringSubmatch(branch)
	if match == nil {
		return ""
	}
	return strings.ToUpper(match[1])
}

// Current returns the current branch, or an empty string if HEAD is detached.
func Current(ctx context.Context, dir string) (string, error) {
	return git(ctx, dir, "branch", "--show-current")
}

// Recent returns the branches of the repo, newest first.
func Recent(ctx context.Context, dir string) ([]Branch, error) {
	refs, err := git(ctx, dir, "for-each-ref", "--format=%(committerdate:unix) %(refname) %(symref)", "refs/heads", "refs/remotes")
	if err != nil {
		return nil, err
	}
	var found []Branch
	for line := range strings.Lines(refs) {
		fields := strings.Fields(line)
		if len(fields) != 2 { // origin/HEAD has a third field
			continue
		}
		name, local := strings.CutPrefix(fields[1], "refs/heads/")
		if !local {
			_, name, _ = strings.Cut(strings.TrimPrefix(name, "refs/remotes/"), "/")
		}
		found = append(found, Branch{Name: name, Exists: true, time: unix(fields[0])})
	}
	if len(found) == 0 {
		return nil, nil // git log fails in a repo without commits
	}
	merges, err := git(ctx, dir, "log", "--all", "--merges", "--max-count=500", "--format=%ct %s")
	if err != nil {
		return nil, err
	}
	for line := range strings.Lines(merges) {
		time, subject, _ := strings.Cut(strings.TrimSpace(line), " ")
		if match := mergeSubject.FindStringSubmatch(subject); match != nil {
			found = append(found, Branch{Name: match[1], time: unix(time)})
		}
	}

	slices.SortStableFunc(found, func(a, b Branch) int { return int(b.time - a.time) })
	var unique []Branch
	index := map[string]int{}
	for _, b := range found {
		if i, seen := index[b.Name]; seen {
			unique[i].Exists = unique[i].Exists || b.Exists
			continue
		}
		index[b.Name] = len(unique)
		unique = append(unique, b)
	}
	return unique, nil
}

// ForIssue returns the branches of one issue, in the same order.
func ForIssue(all []Branch, id string) []Branch {
	var found []Branch
	for _, b := range all {
		if IssueID(b.Name) == id {
			found = append(found, b)
		}
	}
	return found
}

// Next returns the name for the next attempt: impl-1 gives impl-2, and a name
// without a number gets -2. It skips the names in used. A number at the end of
// suggested, the name from Linear, belongs to the title and stays.
func Next(branch, suggested string, used []Branch) string {
	base, n := branch+"-", 2
	match := attempt.FindStringSubmatch(branch)
	if match != nil && branch != suggested && !onlyIssueID.MatchString(branch) {
		last, _ := strconv.Atoi(match[2])
		base, n = match[1], last+1
	}
	for {
		name := base + strconv.Itoa(n)
		if !slices.ContainsFunc(used, func(b Branch) bool { return b.Name == name }) {
			return name
		}
		n++
	}
}

func unix(seconds string) int64 {
	n, _ := strconv.ParseInt(seconds, 10, 64)
	return n
}

func git(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	var exit *exec.ExitError
	if errors.As(err, &exit) { // not wrapped, because the caller treats an ExitError as one from hurl
		return "", fmt.Errorf("git %s: %s", args[0], strings.TrimSpace(string(exit.Stderr)))
	}
	return strings.TrimSpace(string(out)), err
}
