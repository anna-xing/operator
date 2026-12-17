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
	tipTimes := map[string]int64{}
	if output, err := git(directory, "for-each-ref", "--format=%(refname)%00%(committerdate:unix)", "refs/heads", "refs/remotes/origin"); err == nil {
		for _, line := range nonEmptyLines(output) {
			name, seconds, _ := strings.Cut(line, "\x00")
			if parsed, err := strconv.ParseInt(seconds, 10, 64); err == nil {
				tipTimes[name] = parsed
			}
		}
	} else {
		return branchHistory{}, false
	}

	var commits []string
	for _, link := range links {
		if link.Commit != "" && !slices.Contains(commits, link.Commit) {
			commits = append(commits, link.Commit)
		}
	}
	commitTimes := map[string]int64{}
	if len(commits) > 0 {
		arguments := append([]string{"log", "--no-walk=unsorted", "--ignore-missing", "--format=%H %ct"}, commits...)
		if output, err := git(directory, append(arguments, "--")...); err == nil {
			for _, line := range nonEmptyLines(output) {
				hash, seconds, _ := strings.Cut(line, " ")
				if parsed, err := strconv.ParseInt(seconds, 10, 64); err == nil {
					commitTimes[hash] = parsed
				}
			}
		}
	}

	history := branchHistory{defaultBranch: defaultBranch, lastCommit: map[Link]int64{}}
	for _, link := range links {
		if seconds, known := tipTimes["refs/heads/"+link.Branch]; known {
			history.lastCommit[link] = seconds
		} else if seconds, known := tipTimes["refs/remotes/origin/"+link.Branch]; known {
			history.lastCommit[link] = seconds
		} else if link.Commit != "" {
			for hash, seconds := range commitTimes {
				if strings.HasPrefix(hash, link.Commit) {
					history.lastCommit[link] = seconds
					break
				}
			}
		}
	}
	return history, true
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
