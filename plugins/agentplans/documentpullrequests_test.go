package agentplans

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/ghmeier/operator/internal/plugin/plugintest"
	"github.com/ghmeier/operator/plugins/pullrequests"
)

func linkedPlan(links ...Link) doc {
	return doc{file: "plan/sign-in.md", kind: "plan", title: "Plan the sign-in form", updated: "2026-11-12", body: "Started in #99.", links: links}
}

func TestPullRequestsColumnShowsTheLinkedPullRequestsInsteadOfTheNumbersInTheText(t *testing.T) {
	apl := installFakeApl(t, false)
	form, validation := Link{Branch: "feature/sign-in", Commit: "aaa"}, Link{Branch: "feature/validation", Commit: "bbb"}
	merged, open := pullrequests.PullRequest{Number: 12, Merged: true}, pullrequests.PullRequest{Number: 10}
	apl.provider.pullRequestsByLink = map[Link][]pullrequests.PullRequest{
		form:       {merged},
		validation: {open, merged},
	}
	plan := linkedPlan(form, validation)

	model := startedModel(t, apl.newCheckout(t, "storefront", plan))

	line := lineWith(model, plan.title)
	expected := fmt.Sprintf("#%d #%d", merged.Number, open.Number)
	if !strings.HasSuffix(strings.TrimSpace(line), expected) || strings.Contains(line, "#99") {
		t.Fatalf("line = %q, expected the linked pull requests newest first ending in %q", line, expected)
	}
}

func TestPullRequestsColumnShowsNothingForADocumentWhoseLinksHaveNoPullRequests(t *testing.T) {
	apl := installFakeApl(t, false)
	plan := linkedPlan(Link{Branch: "feature/sign-in", Commit: "aaa"})

	model := startedModel(t, apl.newCheckout(t, "storefront", plan))

	if line := lineWith(model, plan.title); strings.Contains(line, "#") {
		t.Fatalf("line = %q", line)
	}
}

func TestPullRequestsAreAskedForAgainOnRefreshUnlessTheLinkMerged(t *testing.T) {
	apl := installFakeApl(t, false)
	merged, open := Link{Branch: "feature/sign-in", Commit: "aaa"}, Link{Branch: "feature/validation", Commit: "bbb"}
	apl.provider.pullRequestsByLink = map[Link][]pullrequests.PullRequest{
		merged: {{Number: 12, Merged: true}},
		open:   {{Number: 13}},
	}
	model := startedModel(t, apl.newCheckout(t, "storefront", linkedPlan(merged, open)))

	letSharedListingsExpire(t)
	plugintest.Press(t, model, "r")

	var asked []Link
	for _, links := range apl.provider.linksAsked {
		asked = append(asked, links...)
	}
	if want := []Link{merged, open, open}; !slices.Equal(asked, want) {
		t.Fatalf("links asked = %v, expected %v", asked, want)
	}
}
