package workflows

import (
	"fmt"
	"testing"

	"github.com/ghmeier/pr-tui/internal/plugin"
	"github.com/ghmeier/pr-tui/internal/plugin/plugintest"
)

func logWithErrorsAt(lineCount int, errorLines ...int) []LogLine {
	lines := make([]LogLine, lineCount)
	for index := range lines {
		lines[index] = LogLine{Time: at(12, 2), Text: fmt.Sprintf("output %d", index)}
	}
	for number, index := range errorLines {
		lines[index] = LogLine{Time: at(12, 2), Kind: LogLineError, Text: fmt.Sprintf("failure %d", number)}
	}
	return lines
}

func openedLog(t *testing.T, provider *fakeProvider, jobIndex int) *plugin.Model {
	t.Helper()
	model := openedScreen(t, provider)
	for range jobIndex {
		plugintest.Press(t, model, "j")
	}
	plugintest.Press(t, model, "enter")
	return model
}

func TestEnterOnAFailedJobOpensItsLogOnTheFirstErrorLine(t *testing.T) {
	provider := newFakeProvider()
	failed := provider.jobs[provider.runs[storefrontRepository][1].ID][1]
	provider.jobLogs[failed.ID] = logWithErrorsAt(300, 120, 250)

	model := openedLog(t, provider, 1)

	assertShows(t, model, failed.Name, "output 100", "failure 0", "output 122")
	assertHides(t, model, "output 5", "output 125", "failure 1")
}

func TestErrorKeysMoveBetweenErrorLinesAndSayWhenThereAreNoMore(t *testing.T) {
	provider := newFakeProvider()
	failed := provider.jobs[provider.runs[storefrontRepository][1].ID][1]
	provider.jobLogs[failed.ID] = logWithErrorsAt(200, 20, 100, 190)
	model := openedLog(t, provider, 1)
	assertShows(t, model, "failure 0")

	plugintest.Press(t, model, "e")

	assertShows(t, model, "failure 1")
	assertHides(t, model, "failure 0")

	plugintest.Press(t, model, "e", "e")

	assertShows(t, model, "failure 2", "No more errors")

	plugintest.Press(t, model, "E", "E")

	assertShows(t, model, "failure 0")

	plugintest.Press(t, model, "E")

	assertShows(t, model, "failure 0", "No more errors")
}

func TestOpeningAnUnfinishedJobsLogSaysItIsNotAvailableYetWithoutFetchingIt(t *testing.T) {
	provider := newFakeProvider()
	running := provider.jobs[provider.runs[storefrontRepository][1].ID][0]
	provider.jobs[provider.runs[storefrontRepository][1].ID][0].Status = RunStatusRunning

	model := openedLog(t, provider, 0)

	assertShows(t, model, "Logs are available once "+running.Name+" finishes.")
	if len(provider.jobLogRequests) != 0 {
		t.Fatalf("the log of an unfinished job was requested: %v", provider.jobLogRequests)
	}
}
