package plugin

import (
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/ghmeier/operator/internal/plugin/plugintest"
	"github.com/ghmeier/operator/internal/ui"
)

func TestHiddenHelpLeavesAKeyOutOfTheHelpLineButTheKeyStillWorks(t *testing.T) {
	var selection Selection
	screen := &fakeScreen{title: "details", help: []string{"j", "next", "o", "open"}}
	host, err := buildHost(t, "plugins = [\"fake\"]\nhidden_help = [\"x\", \"o\"]\n", boardPlugin("fake", boardOpeningScreen(&selection, screen)))
	if err != nil {
		t.Fatal(err)
	}
	model := host.Model()
	plugintest.Start(t, model)
	boardHelp := helpLine(model)

	plugintest.Press(t, model, "x")

	if expected := ansi.Strip(ui.HelpLine("f", "filters", "r", "refresh", "q", "quit")); boardHelp != expected {
		t.Errorf("board help = %q, expected %q", boardHelp, expected)
	}
	if expected := ansi.Strip(ui.HelpLine("j", "next", "esc", "back")); helpLine(model) != expected {
		t.Errorf("screen help = %q, expected %q", helpLine(model), expected)
	}
}
