package agentplans

import (
	"slices"
	"strconv"
	"strings"

	"github.com/ghmeier/operator/plugins/pullrequests"
)

type branchHistory struct {
	defaultBranch string
	lastCommit    map[Link]int64
}

func readBranchHistory(directory string, links []Link) (branchHistory, bool) {
	defaultBranch, err := defaultBranchOf(directory)
	if err != nil {
		return branchHistory{}, false
	}
	tipTimes, err := timesByKey(directory, "\x00", "for-each-ref", "--format=%(refname)%00%(committerdate:unix)", "refs/heads", "refs/remotes/origin")
	if err != nil {
		return branchHistory{}, false
	}
	var commits []string
	for _, link := range links {
		if link.Commit != "" && !slices.Contains(commits, link.Commit) {
			commits = append(commits, link.Commit)
		}
	}
	var commitTimes map[string]int64
	if len(commits) > 0 {
		commitTimes, _ = timesByKey(directory, " ", append([]string{"log", "--no-walk=unsorted", "--ignore-missing", "--format=%H %ct"}, append(commits, "--")...)...)
	}

	history := branchHistory{defaultBranch: defaultBranch, lastCommit: map[Link]int64{}}
	for _, link := range links {
		if seconds, known := tipTimes["refs/heads/"+link.Branch]; known {
			history.lastCommit[link] = seconds
		} else if seconds, known := tipTimes["refs/remotes/origin/"+link.Branch]; known {
			history.lastCommit[link] = seconds
		} else if seconds, known := commitTimes[link.Commit]; known {
			history.lastCommit[link] = seconds
		}
	}
	return history, true
}

func timesByKey(directory, separator string, arguments ...string) (map[string]int64, error) {
	output, err := git(directory, arguments...)
	if err != nil {
		return nil, err
	}
	times := map[string]int64{}
	for _, line := range nonEmptyLines(output) {
		key, seconds, _ := strings.Cut(line, separator)
		if parsed, err := strconv.ParseInt(seconds, 10, 64); err == nil {
			times[key] = parsed
		}
	}
	return times, nil
}

func linkedBranchesWithoutPullRequest(doc Doc, pullRequests []pullrequests.PullRequest, history branchHistory, readable bool) []Link {
	if !readable {
		return nil
	}
	var branches []Link
	for _, link := range doc.Links {
		if link.Branch == "" || link.Branch == history.defaultBranch {
			continue
		}
		if slices.ContainsFunc(pullRequests, func(pullRequest pullrequests.PullRequest) bool { return pullRequest.HeadBranch == link.Branch }) {
			continue
		}
		if index := slices.IndexFunc(branches, func(listed Link) bool { return listed.Branch == link.Branch }); index >= 0 {
			branches[index] = link
			continue
		}
		branches = append(branches, link)
	}
	slices.SortStableFunc(branches, func(left, right Link) int {
		leftTime, leftKnown := history.lastCommit[left]
		rightTime, rightKnown := history.lastCommit[right]
		switch {
		case leftKnown && rightKnown:
			return int(leftTime - rightTime)
		case leftKnown:
			return -1
		case rightKnown:
			return 1
		}
		return 0
	})
	return branches
}
