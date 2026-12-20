package github

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/ghmeier/operator/internal/shell"
	"github.com/ghmeier/operator/plugins/pullrequests"
)

type commitNodes struct {
	Nodes []struct{ Commit commitNode }
}

type commitNode struct {
	StatusCheckRollup *struct {
		State    string
		Contexts struct {
			CheckRunCountsByState      []stateCount
			StatusContextCountsByState []stateCount
		}
	}
	Status map[string]*struct{ State string }
}

type stateCount struct {
	State string
	Count int
}

func (commits commitNodes) latest() commitNode {
	if len(commits.Nodes) == 0 {
		return commitNode{}
	}
	return commits.Nodes[0].Commit
}

func (github *provider) ciStatesSelection() string {
	if len(github.ignoredStatuses) == 0 {
		return "url commits(last: 1) { nodes { commit { statusCheckRollup { state } } } }"
	}
	var ignored strings.Builder
	for index, name := range github.ignoredStatuses {
		fmt.Fprintf(&ignored, " ignored%d: context(name: %s) { state }", index, graphQLString(name))
	}
	return "url commits(last: 1) { nodes { commit { statusCheckRollup { state contexts { checkRunCountsByState { state count } statusContextCountsByState { state count } } } status {" + ignored.String() + " } } } }"
}

func (github *provider) CIStates(source pullrequests.Repository) (map[string]pullrequests.CIState, error) {
	selection := github.ciStatesSelection()
	output, err := shell.Run(github.openPullRequestsCommand(source, ciStatesQuery(selection), selection)...)
	if err != nil {
		return nil, err
	}
	var response struct {
		Data struct {
			Repository openPullRequests[struct {
				URL     string `json:"url"`
				Commits commitNodes
			}]
		}
	}
	if err := json.Unmarshal(output, &response); err != nil {
		return nil, err
	}
	states := map[string]pullrequests.CIState{}
	for _, node := range response.Data.Repository.nodes() {
		states[node.URL] = node.Commits.latest().ciState()
	}
	return states, nil
}

func (commit commitNode) ciState() pullrequests.CIState {
	if commit.StatusCheckRollup == nil {
		return pullrequests.CIStateNone
	}
	var ignored []string
	for _, status := range commit.Status {
		if status != nil {
			ignored = append(ignored, status.State)
		}
	}
	if len(ignored) == 0 {
		return ciStateFrom(commit.StatusCheckRollup.State)
	}
	return commit.ciStateWithout(ignored)
}

func (commit commitNode) ciStateWithout(ignored []string) pullrequests.CIState {
	contexts := commit.StatusCheckRollup.Contexts
	statuses := slices.Clone(contexts.StatusContextCountsByState)
	for index := range statuses {
		for _, state := range ignored {
			if statuses[index].State == state {
				statuses[index].Count--
			}
		}
	}
	combined := pullrequests.CIStateNone
	for _, counted := range slices.Concat(contexts.CheckRunCountsByState, statuses) {
		if counted.Count < 1 {
			continue
		}
		switch counted.State {
		case "FAILURE", "ERROR", "TIMED_OUT", "CANCELLED", "ACTION_REQUIRED", "STARTUP_FAILURE":
			return pullrequests.CIStateFailing
		case "SUCCESS", "NEUTRAL", "SKIPPED":
			if combined == pullrequests.CIStateNone {
				combined = pullrequests.CIStatePassing
			}
		default:
			combined = pullrequests.CIStateRunning
		}
	}
	return combined
}

const mergeStateAttempts = 5

var mergeStateRetryDelay = time.Second

// GitHub works out a merge state only once it is asked for, and answers UNKNOWN until it has.
func (github *provider) ReadyToMerge(source pullrequests.Repository, pullRequests []pullrequests.PullRequest) (map[string]bool, error) {
	ready := map[string]bool{}
	unanswered := pullRequests
	for attempt := range mergeStateAttempts {
		if attempt > 0 {
			time.Sleep(mergeStateRetryDelay)
		}
		states, defaultBranch, err := mergeStates(source, unanswered)
		if err != nil {
			return nil, err
		}
		var stillUnknown []pullrequests.PullRequest
		for _, pr := range unanswered {
			switch states[pr.Number] {
			case "UNKNOWN":
				stillUnknown = append(stillUnknown, pr)
			case "CLEAN", "UNSTABLE", "HAS_HOOKS":
				ready[pr.URL] = pr.BaseBranch == defaultBranch
			}
		}
		if len(stillUnknown) == 0 {
			break
		}
		unanswered = stillUnknown
	}
	return ready, nil
}

func mergeStates(source pullrequests.Repository, pullRequests []pullrequests.PullRequest) (states map[int]string, defaultBranch string, err error) {
	var selections strings.Builder
	for _, pr := range pullRequests {
		fmt.Fprintf(&selections, " pullRequest%d: pullRequest(number: %d) { number mergeStateStatus }", pr.Number, pr.Number)
	}
	query := "query($owner: String!, $name: String!) { repository(owner: $owner, name: $name) { defaultBranchRef { name }" + selections.String() + " } }"
	output, err := shell.Run("gh", "api", "graphql", "-f", "query="+query, "-f", "owner="+source.Owner, "-f", "name="+source.Name)
	if err != nil {
		return nil, "", err
	}
	var response struct {
		Data struct {
			Repository map[string]*struct {
				Name             string
				Number           int
				MergeStateStatus string
			}
		}
	}
	if err := json.Unmarshal(output, &response); err != nil {
		return nil, "", err
	}
	states = map[int]string{}
	for field, node := range response.Data.Repository {
		switch {
		case node == nil:
		case field == "defaultBranchRef":
			defaultBranch = node.Name
		default:
			states[node.Number] = node.MergeStateStatus
		}
	}
	return states, defaultBranch, nil
}
