package agentplans

import (
	"strings"
	"testing"

	"github.com/ghmeier/operator/internal/plugin/plugintest"
)

func TestPOpensTheLinkedDocumentOnTheAgentPlansTab(t *testing.T) {
	example := newPlanFixture(t)
	example.first.body = "The linked body text.\n"
	bodyText := strings.TrimSpace(example.first.body)
	example.checkout = example.apl.newCheckout(t, example.linked.Repository.Name, example.first)
	model := example.startedWithPullRequests(t)

	plugintest.Press(t, model, "P")
	opened := strings.Join(screenLines(model), "\n")
	plugintest.Press(t, model, "esc")

	if !strings.Contains(opened, example.first.title) || !strings.Contains(opened, bodyText) {
		t.Fatalf("the document is not shown:\n%s", opened)
	}
	if lineWith(model, example.first.title) == "" || lineWith(model, "Updated") == "" {
		t.Fatalf("closing the document does not show the agent plans board:\n%s", strings.Join(screenLines(model), "\n"))
	}
}

func TestPIsOnlyOfferedForAPullRequestWithALinkedDocument(t *testing.T) {
	example := newPlanFixture(t)
	model := example.startedWithPullRequests(t)
	offeredForLinked := strings.Contains(strings.Join(screenLines(model), "\n"), "P plan")

	plugintest.Press(t, model, "j")
	offeredForUnlinked := strings.Contains(strings.Join(screenLines(model), "\n"), "P plan")
	plugintest.Press(t, model, "P")

	if !offeredForLinked || offeredForUnlinked {
		t.Fatalf("offered for the linked pull request = %t, for the other = %t", offeredForLinked, offeredForUnlinked)
	}
	if lineWith(model, "Review requested") == "" {
		t.Fatalf("pressing the key opened something:\n%s", strings.Join(screenLines(model), "\n"))
	}
}

func TestPAsksWhichDocumentToOpenWhenTwoAreLinked(t *testing.T) {
	example := newPlanFixture(t)
	example.withBothDocs(t)
	model := example.startedWithPullRequests(t)

	plugintest.Press(t, model, "P")
	asked := strings.Join(screenLines(model), "\n")
	plugintest.Press(t, model, "down", "enter")

	for _, label := range []string{example.first.kind + ": " + example.first.title, example.second.kind + ": " + example.second.title} {
		if !strings.Contains(asked, label) {
			t.Fatalf("the menu does not offer %q:\n%s", label, asked)
		}
	}
	if line := lineWith(model, example.second.file); !strings.Contains(line, example.second.title) {
		t.Fatalf("the second document is not shown:\n%s", strings.Join(screenLines(model), "\n"))
	}
}
