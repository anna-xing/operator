package pullrequests

import (
	"slices"
	"testing"
)

func TestLabelMenuListsRepositoryAndOwnLabelsMarkingTheAppliedOnes(t *testing.T) {
	provider := newFakeProvider()
	provider.pullRequests[2].Labels = []string{"bug", "legacy"}
	pr := provider.pullRequest(3)
	model := loadedBoardWith(t, provider)

	press(t, model, "down", "down", "L")

	expected := []string{appliedLabelMark + "bug", "docs", appliedLabelMark + "legacy", "needs design"}
	if options := menuOptions(model, "Label "+pr.Label()); !slices.Equal(options, expected) {
		t.Fatalf("options = %v, expected %v", options, expected)
	}
}

func TestPickingALabelInTheMenuAddsItWhenNotAppliedAndRemovesItWhenApplied(t *testing.T) {
	cases := map[string]struct {
		keys            []string
		expectedAdded   []string
		expectedRemoved []string
	}{
		"an unapplied label is added": {[]string{"d", "o", "c", "s"}, []string{"docs"}, nil},
		"an applied label is removed": {[]string{"b", "u", "g"}, nil, []string{"bug"}},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			provider := newFakeProvider()
			provider.pullRequests[2].Labels = []string{"bug"}
			pr := provider.pullRequest(3)
			model := loadedBoardWith(t, provider)

			press(t, model, "down", "down", "L")
			press(t, model, test.keys...)
			press(t, model, "enter")

			assertCalls(t, provider, changeLabelsCall(pr, test.expectedAdded, test.expectedRemoved))
		})
	}
}
