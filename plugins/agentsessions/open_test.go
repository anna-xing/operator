package agentsessions

import (
	"slices"
	"strings"
	"testing"

	"github.com/ghmeier/operator/internal/plugin/plugintest"
)

func TestOpenSessionOpensThePageOfTheSession(t *testing.T) {
	fixture := newBoardFixture()
	session := fixture.mentioning("storefront-1", fixture.signIn)
	session.URL = "https://agents.test/41"
	model := fixture.start(t, &fakeProvider{sessions: []Session{session}})
	commands := recordWindowCommands(t)

	plugintest.Press(t, model, "s")

	if ran := commands.all(); len(ran) != 1 || !slices.Contains(ran[0], session.URL) {
		t.Fatalf("ran = %q", ran)
	}
}

func TestOpenSessionIsHiddenWhenTheSessionHasNoPage(t *testing.T) {
	fixture := newBoardFixture()
	model := fixture.start(t, &fakeProvider{sessions: []Session{fixture.mentioning("storefront-1", fixture.signIn)}})

	if help := helpLine(model); !strings.Contains(help, "message session") || strings.Contains(help, "open session") {
		t.Fatalf("help = %q", help)
	}
}
