package agentplans

import (
	"flag"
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

type branchPlan struct {
	planFixture
	provider   *pullrequeststest.Provider
	repository *gitRepository
	signIn     Link
}

func newBranchPlan(t *testing.T, withPullRequest bool, branches ...string) branchPlan {
	t.Helper()
	example := newPlanFixture(t)
	signIn := example.first.links[0]
	example.first.links = nil
	if withPullRequest {
		example.first.links = []Link{signIn}
	}
	for _, branch := range branches {
		example.first.links = append(example.first.links, Link{Branch: branch, Commit: "ccc"})
	}
	example.checkout = example.apl.newCheckout(t, example.linked.Repository.Name, example.first)
	provider := &pullrequeststest.Provider{
		Source: example.linked.Repository,
		Diffs:  map[string]string{example.linked.URL: addedFileDiff("sign_in.py", "from the pull request")},
	}
	if withPullRequest {
		example.apl.provider.pullRequestsByLink = map[Link][]pullrequests.PullRequest{signIn: {example.linked}}
	}
	repository := newGitRepository(t, example.checkout)
	repository.commit("base.txt", "base")
	return branchPlan{planFixture: example, provider: provider, repository: repository, signIn: signIn}
}

func addedFileDiff(path, line string) string {
	return fmt.Sprintf("diff --git a/%[1]s b/%[1]s\n--- a/%[1]s\n+++ b/%[1]s\n@@ -1 +1,2 @@\n kept\n+%[2]s\n", path, line)
}

func (plan branchPlan) opened(t *testing.T) *plugin.Model {
	t.Helper()
	model := startedWithProvider(t, plan.provider, plan.checkout)
	plugintest.Press(t, model, "tab", "d")
	return model
}

func assertShownInOrder(t *testing.T, model *plugin.Model, expected ...string) {
	t.Helper()
	shown := shownText(model)
	last := -1
	for _, text := range expected {
		position := strings.Index(shown, text)
		if position <= last {
			t.Fatalf("%q is not shown after the text before it:\n%s", text, shown)
		}
		last = position
	}
}

func TestChangesViewListsABranchWithoutAPullRequestAfterThePullRequestsWithItsFiles(t *testing.T) {
	plan := newBranchPlan(t, true, "feature/local")
	plan.repository.branchWithCommit("feature/local", "local.py", "from the branch")

	model := plan.opened(t)

	assertShownInOrder(t, model, fmt.Sprintf("#%d %s", plan.linked.Number, plan.linked.Title), "sign_in.py",
		"feature/local", "no pull request", "local.py")
}

func TestChangesViewShowsTheDiffOfABranchWithoutAPullRequestAndItsPosition(t *testing.T) {
	plan := newBranchPlan(t, true, "feature/local")
	plan.repository.branchWithCommit("feature/local", "local.py", "from the branch")
	model := plan.opened(t)

	plugintest.Press(t, model, "j")

	if shown := shownText(model); !strings.Contains(shown, "from the branch") || !strings.Contains(shown, "part 2 of 2") {
		t.Fatalf("the view does not show the branch's diff and its position:\n%s", shown)
	}
}

func TestChangesKeyIsOfferedForAPlanWhoseOnlyLinkIsABranchWithoutAPullRequest(t *testing.T) {
	plan := newBranchPlan(t, false, "feature/local")
	plan.repository.branchWithCommit("feature/local", "local.py", "from the branch")
	model := startedWithProvider(t, plan.provider, plan.checkout)
	plugintest.Press(t, model, "tab")
	offered := strings.Contains(shownText(model), "d changes")

	plugintest.Press(t, model, "d")

	if !offered || !strings.Contains(shownText(model), "local.py") {
		t.Fatalf("offered = %t:\n%s", offered, shownText(model))
	}
}

func TestChangesViewListsBranchesByTheDateOfTheirLastCommitOldestFirst(t *testing.T) {
	plan := newBranchPlan(t, false, "feature/newer", "feature/older")
	plan.repository.branchWithCommit("feature/older", "older.py", "older")
	plan.repository.branchWithCommit("feature/newer", "newer.py", "newer")

	model := plan.opened(t)

	assertShownInOrder(t, model, "feature/older", "feature/newer")
}

func TestTwoBranchesThatChangeTheSameFileEachShowTheirOwnDiff(t *testing.T) {
	plan := newBranchPlan(t, false, "feature/one", "feature/two")
	plan.repository.branchWithCommit("feature/one", "shared.py", "written on one")
	plan.repository.branchWithCommit("feature/two", "shared.py", "written on two")
	model := plan.opened(t)
	first := shownText(model)

	plugintest.Press(t, model, "j")

	second := shownText(model)
	if !strings.Contains(first, "written on one") || strings.Contains(first, "written on two") ||
		!strings.Contains(second, "written on two") || strings.Contains(second, "written on one") {
		t.Fatalf("first:\n%s\nsecond:\n%s", first, second)
	}
}

type sessionStandIn struct {
	received []string
	ended    bool
}

func (*sessionStandIn) Name() string { return "session-stand-in" }

func (*sessionStandIn) Flags(*flag.FlagSet) {}

func (stand *sessionStandIn) Setup(host *plugin.Host) error {
	host.AddAction(BoardName, plugin.Action{
		Key: "w", Takes: pullrequests.CommentKind, Label: "send to session",
		Applies: func(plugin.Selection) bool { return !stand.ended },
		Run: func(selection plugin.Selection) plugin.Effect {
			stand.received = append(stand.received, selection.Value.(pullrequests.Comment).Message())
			return plugin.Effect{Notice: "handed over"}
		},
	})
	return nil
}

func (plan branchPlan) openedWithSession(t *testing.T, stand *sessionStandIn) *plugin.Model {
	t.Helper()
	topLevel := fmt.Sprintf("plugins = [%q, %q, \"session-stand-in\"]\n[pull_requests]\nprovider = %q\n",
		pullrequests.BoardName, pluginName, pullrequeststest.Register(t, plan.provider))
	model := hostWithConfiguration(t, topLevel, append(plugin.Registered(), stand), []string{plan.checkout}).Model()
	plugintest.Start(t, model)
	plugintest.Resize(t, model, 200, 30)
	plugintest.Press(t, model, "tab", "d")
	return model
}

func TestCommentOnABranchFileIsHandedToASessionAndNeverPosted(t *testing.T) {
	plan := newBranchPlan(t, false, "feature/local")
	tip := plan.repository.branchWithCommit("feature/local", "local.py", "from the branch")
	writesComment(t, "Rename this.")
	stand := &sessionStandIn{}
	model := plan.openedWithSession(t, stand)

	plugintest.Press(t, model, "c", "w")

	received := stand.received
	if len(received) != 1 || !strings.Contains(received[0], "feature/local") || !strings.Contains(received[0], "local.py") || !strings.Contains(received[0], "Commit: "+tip) || !strings.HasSuffix(received[0], "Rename this.") {
		t.Fatalf("handed over = %q", received)
	}
	if posted := plan.provider.PostedComments(); len(posted) != 0 {
		t.Fatalf("posted = %+v", posted)
	}
}

func TestCommentOnABranchFileWithoutASessionSaysSoAndDoesNotOpenTheEditor(t *testing.T) {
	plan := newBranchPlan(t, false, "feature/local")
	plan.repository.branchWithCommit("feature/local", "local.py", "from the branch")
	editorOpened := false
	original := plugin.RunEditor
	t.Cleanup(func() { plugin.RunEditor = original })
	plugin.RunEditor = func(path string, finished func(error) tea.Msg) tea.Cmd {
		editorOpened = true
		return nil
	}
	model := plan.opened(t)

	plugintest.Press(t, model, "c")

	if !strings.Contains(shownText(model), "No agent session is working on this plan") || editorOpened || len(plan.provider.PostedComments()) != 0 {
		t.Fatalf("editor opened = %t, posted = %+v:\n%s", editorOpened, plan.provider.PostedComments(), shownText(model))
	}
}

func TestCommentOnABranchFileIsKeptWhenTheSessionEndsWhileItIsBeingWritten(t *testing.T) {
	plan := newBranchPlan(t, false, "feature/local")
	plan.repository.branchWithCommit("feature/local", "local.py", "from the branch")
	stand := &sessionStandIn{}
	model := plan.openedWithSession(t, stand)
	var opened []string
	original := plugin.RunEditor
	t.Cleanup(func() { plugin.RunEditor = original })
	plugin.RunEditor = func(path string, finished func(error) tea.Msg) tea.Cmd {
		return func() tea.Msg {
			previous, _ := os.ReadFile(path)
			opened = append(opened, string(previous))
			os.WriteFile(path, []byte("Rename this."), 0o600)
			stand.ended = true
			return finished(nil)
		}
	}
	plugintest.Press(t, model, "c")
	stand.ended = false

	plugintest.Press(t, model, "c")

	if len(opened) != 2 || !strings.Contains(opened[1], "Rename this.") {
		t.Fatalf("the editor opened with %q", opened)
	}
}
