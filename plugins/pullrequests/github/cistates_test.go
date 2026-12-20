package github

import (
	"fmt"
	"strings"
	"testing"

	"github.com/ghmeier/operator/plugins/pullrequests"
)

func TestCIStatesLeaveOutTheIgnoredStatuses(t *testing.T) {
	for _, example := range []struct {
		name, checkRuns, statuses, ignored string
		expected                           pullrequests.CIState
	}{
		{"only an ignored status is pending", `{"state": "SUCCESS", "count": 3}`, `{"state": "PENDING", "count": 1}`, `"ignored0": {"state": "PENDING"}, "ignored1": null`, pullrequests.CIStatePassing},
		{"both ignored statuses are pending", `{"state": "SUCCESS", "count": 3}`, `{"state": "PENDING", "count": 2}`, `"ignored0": {"state": "PENDING"}, "ignored1": {"state": "PENDING"}`, pullrequests.CIStatePassing},
		{"another status is pending", `{"state": "SUCCESS", "count": 3}`, `{"state": "PENDING", "count": 2}`, `"ignored0": {"state": "PENDING"}`, pullrequests.CIStateRunning},
		{"a check is running", `{"state": "SKIPPED", "count": 1}, {"state": "IN_PROGRESS", "count": 1}, {"state": "SUCCESS", "count": 1}`, `{"state": "PENDING", "count": 1}`, `"ignored0": {"state": "PENDING"}`, pullrequests.CIStateRunning},
		{"a check failed", `{"state": "IN_PROGRESS", "count": 1}, {"state": "FAILURE", "count": 1}`, `{"state": "SUCCESS", "count": 1}`, `"ignored0": {"state": "SUCCESS"}`, pullrequests.CIStateFailing},
		{"nothing else ran", ``, `{"state": "PENDING", "count": 1}`, `"ignored0": {"state": "PENDING"}`, pullrequests.CIStateNone},
		{"no ignored status was posted", ``, ``, `"ignored0": null`, pullrequests.CIStateRunning},
	} {
		stubShell(t, fmt.Sprintf(`{"data": {"repository": {"pullRequests": {"nodes": [{"url": "first", "commits": {"nodes": [{"commit": {
		  "statusCheckRollup": {"state": "PENDING", "contexts": {"checkRunCountsByState": [%s], "statusContextCountsByState": [%s]}},
		  "status": {%s}
		}}]}}]}}}}`, example.checkRuns, example.statuses, example.ignored))
		github := providerFor(storefront)
		github.ignoredStatuses = []string{"approvals", "release-freeze"}

		states, err := github.CIStates(storefront)

		if err != nil || states["first"] != example.expected {
			t.Errorf("%s: state = %v, err = %v, expected %v", example.name, states["first"], err, example.expected)
		}
	}
}

func mergeStateResponse(states map[int]string) string {
	var fields strings.Builder
	for number, state := range states {
		fmt.Fprintf(&fields, `, "pullRequest%d": {"number": %d, "mergeStateStatus": %q}`, number, number, state)
	}
	return `{"data": {"repository": {"defaultBranchRef": {"name": "main"}` + fields.String() + `}}}`
}

func pullRequestInto(base string, number int) pullrequests.PullRequest {
	return pullrequests.PullRequest{Number: number, URL: fmt.Sprint(number), BaseBranch: base}
}

func TestReadyToMergeFollowsTheMergeStateOfPullRequestsIntoTheDefaultBranch(t *testing.T) {
	stubShell(t, mergeStateResponse(map[int]string{1: "CLEAN", 2: "UNSTABLE", 3: "BLOCKED", 4: "CLEAN"}))

	ready, err := providerFor(storefront).ReadyToMerge(storefront, []pullrequests.PullRequest{
		pullRequestInto("main", 1), pullRequestInto("main", 2), pullRequestInto("main", 3), pullRequestInto("feature", 4),
	})

	if err != nil || !ready["1"] || !ready["2"] || ready["3"] || ready["4"] {
		t.Fatalf("ready = %v, err = %v", ready, err)
	}
}

func TestReadyToMergeAsksAgainOnlyForPullRequestsWhoseStateIsUnknown(t *testing.T) {
	original := mergeStateRetryDelay
	mergeStateRetryDelay = 0
	t.Cleanup(func() { mergeStateRetryDelay = original })
	answers := []string{mergeStateResponse(map[int]string{1: "CLEAN", 2: "UNKNOWN"}), mergeStateResponse(map[int]string{2: "CLEAN"})}
	asked := 0
	stub := stubShellWith(t, func([]string) ([]byte, error) {
		asked++
		return []byte(answers[asked-1]), nil
	})

	ready, err := providerFor(storefront).ReadyToMerge(storefront, []pullrequests.PullRequest{pullRequestInto("main", 1), pullRequestInto("main", 2)})

	if err != nil || !ready["1"] || !ready["2"] {
		t.Fatalf("ready = %v, err = %v", ready, err)
	}
	if again := stub.commands[1][4]; strings.Contains(again, "number: 1)") || !strings.Contains(again, "number: 2)") {
		t.Fatalf("second query = %s", again)
	}
}
