package pullrequests

import (
	"errors"
	"strings"
	"testing"
)

func TestReadyMarkReplacesPassingCIButNotOtherMarks(t *testing.T) {
	approved := PullRequest{ReviewDecision: ReviewDecisionApproved}
	for _, example := range []struct {
		pr       PullRequest
		status   CIStatus
		expected string
	}{
		{approved, CIStatus{State: CIStatePassing, ReadyToMerge: true}, "🚢 ✅"},
		{approved, CIStatus{State: CIStateFailing, ReadyToMerge: true}, "🚢 ✅ 🔴"},
		{approved, CIStatus{State: CIStatePassing}, "✅ 🟢"},
	} {
		if marks := rowFor(example.pr).stateMarks(testReviewTeam, example.status); marks != example.expected {
			t.Errorf("state marks = %q, expected %q", marks, example.expected)
		}
	}
}

func TestOnlyTheProviderDecidesWhatIsReadyToMerge(t *testing.T) {
	provider := newFakeProvider()
	provider.pullRequests[2].ReviewDecision = ReviewDecisionChangesRequested
	ready, other := provider.pullRequest(3), provider.pullRequest(1)
	provider.ready = map[string]bool{ready.URL: true}

	model := loadedBoardWith(t, provider)

	if !strings.Contains(lineWith(t, model, ready.Title), "🚢") || strings.Contains(lineWith(t, model, other.Title), "🚢") {
		t.Fatalf("board:\n%s", view(model))
	}
}

func TestAFailedMergeStateLookupKeepsTheCIMarks(t *testing.T) {
	provider := newFakeProvider()
	passing := provider.pullRequest(3)
	provider.ciStates = map[string]CIState{passing.URL: CIStatePassing}
	provider.failures["ReadyToMerge"] = errors.New("merge states are unavailable")

	model := loadedBoardWith(t, provider)

	if !strings.Contains(lineWith(t, model, passing.Title), "🟢") {
		t.Fatalf("board:\n%s", view(model))
	}
}
