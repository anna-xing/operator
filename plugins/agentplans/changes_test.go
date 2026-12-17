package agentplans

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/ghmeier/operator/internal/plugin"
	"github.com/ghmeier/operator/internal/plugin/plugintest"
	"github.com/ghmeier/operator/plugins/pullrequests"
	"github.com/ghmeier/operator/plugins/pullrequests/pullrequeststest"
)

type changesFixture struct {
	planFixture
	provider *pullrequeststest.Provider
	form     pullrequests.PullRequest
	rules    pullrequests.PullRequest
	paths    map[string][]string
}

func newChangesFixture(t *testing.T) changesFixture {
	t.Helper()
	example := newPlanFixture(t)
	formLink, rulesLink := Link{Branch: "feature/sign-in", Commit: "aaa"}, Link{Branch: "feature/rules", Commit: "bbb"}
	example.first.links = []Link{formLink, rulesLink}
	example.checkout = example.apl.newCheckout(t, example.linked.Repository.Name, example.first)
	form, rules := example.linked, example.unlinked
	form.Merged = true
	example.apl.provider.pullRequestsByLink = map[Link][]pullrequests.PullRequest{formLink: {form}, rulesLink: {rules}}
	paths := map[string][]string{form.URL: {"sign_in.py", "form.py"}, rules.URL: {"rules.py"}}
	diffs := map[string]string{}
	for url, files := range paths {
		for _, path := range files {
			diffs[url] += fmt.Sprintf("diff --git a/%[1]s b/%[1]s\n--- a/%[1]s\n+++ b/%[1]s\n@@ -1 +1,2 @@\n kept\n+added in %[1]s\n", path)
		}
	}
	return changesFixture{
		planFixture: example,
		provider:    &pullrequeststest.Provider{Source: form.Repository, Diffs: diffs, DiffFailure: map[string]error{}},
		form:        form,
		rules:       rules,
		paths:       paths,
	}
}

func (example changesFixture) onPlans(t *testing.T) *plugin.Model {
	t.Helper()
	model := startedWithProvider(t, example.provider, example.checkout)
	plugintest.Press(t, model, "tab")
	return model
}

func shownText(model *plugin.Model) string {
	return strings.Join(screenLines(model), "\n")
}

func writesComment(t *testing.T, text string) {
	t.Helper()
	original := plugin.RunEditor
	t.Cleanup(func() { plugin.RunEditor = original })
	plugin.RunEditor = func(path string, finished func(error) tea.Msg) tea.Cmd {
		return func() tea.Msg {
			os.WriteFile(path, []byte(text), 0o600)
			return finished(nil)
		}
	}
}

func TestChangesKeyOpensOneViewWithTheFilesOfEachPullRequestUnderItsHeading(t *testing.T) {
	example := newChangesFixture(t)
	model := example.onPlans(t)

	plugintest.Press(t, model, "d")

	shown := shownText(model)
	expected := []string{
		example.first.title, fmt.Sprintf("#%d %s", example.form.Number, example.form.Title), example.paths[example.form.URL][0], example.paths[example.form.URL][1],
		fmt.Sprintf("#%d %s", example.rules.Number, example.rules.Title), example.paths[example.rules.URL][0],
	}
	last := -1
	for _, text := range expected {
		position := strings.Index(shown, text)
		if position <= last {
			t.Fatalf("%q is not shown after the text before it:\n%s", text, shown)
		}
		last = position
	}
}

func TestMovingPastTheLastFileOfAPullRequestReachesTheFirstFileOfTheNext(t *testing.T) {
	example := newChangesFixture(t)
	model := example.onPlans(t)
	plugintest.Press(t, model, "d")
	filesOfFirst := len(example.paths[example.form.URL])

	plugintest.Press(t, model, strings.Split(strings.Repeat("j", filesOfFirst), "")...)

	shown := shownText(model)
	for _, text := range []string{example.rules.Label(), example.rules.Title, "file 3 of 3 · pull request 2 of 2"} {
		if !strings.Contains(shown, text) {
			t.Fatalf("the view does not show %q after moving past the files of %s:\n%s", text, example.form.Label(), shown)
		}
	}
}

func TestPullRequestWhoseDiffFailsShowsItsErrorWhileTheOtherStaysReadable(t *testing.T) {
	example := newChangesFixture(t)
	example.provider.DiffFailure[example.rules.URL] = errors.New("the diff is gone")
	model := example.onPlans(t)

	plugintest.Press(t, model, "d")

	shown := shownText(model)
	for _, text := range []string{example.rules.Title, "the diff is gone", example.paths[example.form.URL][0], "added in " + example.paths[example.form.URL][0]} {
		if !strings.Contains(shown, text) {
			t.Fatalf("the view does not show %q:\n%s", text, shown)
		}
	}
}

func TestCommentWrittenInTheViewIsPostedToThePullRequestOfTheFileUnderTheCursor(t *testing.T) {
	example := newChangesFixture(t)
	writesComment(t, "Please rename this.")
	model := example.onPlans(t)
	plugintest.Press(t, model, "d", "j", "j")
	letSharedListingsExpire(t)
	listingsBefore := example.apl.loadCount()

	plugintest.Press(t, model, "c")

	posted := example.provider.PostedComments()
	if len(posted) != 1 || posted[0].PullRequest.URL != example.rules.URL || posted[0].Target.Path != example.paths[example.rules.URL][0] || posted[0].Body != "Please rename this." {
		t.Fatalf("posted = %+v", posted)
	}
	if listings := example.apl.loadCount(); listings != listingsBefore {
		t.Fatalf("the plan board listed %d times after the comment, %d before", listings, listingsBefore)
	}
}

func TestChangesKeyIsNotOfferedWhenThePullRequestsPluginIsOff(t *testing.T) {
	example := newChangesFixture(t)
	model := startedModel(t, example.checkout)

	offered := strings.Contains(shownText(model), "changes")
	plugintest.Press(t, model, "d")

	if offered || strings.Contains(shownText(model), example.form.Title) {
		t.Fatalf("offered = %t:\n%s", offered, shownText(model))
	}
}

func TestChangesKeyOnTheDocumentScreenOpensTheViewAndEscapeReturnsToTheDocument(t *testing.T) {
	example := newChangesFixture(t)
	model := example.onPlans(t)
	plugintest.Press(t, model, "enter")
	offered := strings.Contains(shownText(model), "d changes")

	plugintest.Press(t, model, "d")
	opened := shownText(model)
	plugintest.Press(t, model, "esc")

	if !offered || !strings.Contains(opened, example.form.Title) || !strings.Contains(shownText(model), example.first.title) || strings.Contains(shownText(model), example.form.Title) {
		t.Fatalf("offered = %t, opened:\n%s\nafter escape:\n%s", offered, opened, shownText(model))
	}
}
