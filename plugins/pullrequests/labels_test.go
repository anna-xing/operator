package pullrequests

import (
	"slices"
	"testing"
)

func TestLabelMenuListsRepositoryAndOwnLabelsMarkingAppliedOnesAndPickingAddsOrRemoves(t *testing.T) {
	provider := newFakeProvider()
	provider.pullRequests[2].Labels = []string{"bug", "legacy"}
	pr := provider.pullRequest(3)
	model := loadedBoardWith(t, provider)

	press(t, model, "down", "down", "L")

	expected := []string{appliedLabelMark + "bug", "docs", appliedLabelMark + "legacy", "needs design"}
	if options := menuOptions(model, "Label "+pr.Label()); !slices.Equal(options, expected) {
		t.Fatalf("options = %v, expected %v", options, expected)
	}

	press(t, model, "d", "o", "c", "s", "enter")
	press(t, model, "L", "b", "u", "g", "enter")

	assertCalls(t, provider,
		changeLabelsCall(pr, []string{"docs"}, nil),
		changeLabelsCall(pr, nil, []string{"bug"}),
	)
}
