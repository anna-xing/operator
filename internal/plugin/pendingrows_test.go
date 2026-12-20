package plugin

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/ghmeier/operator/internal/plugin/plugintest"
)

func drawnFaint(t *testing.T, model *Model, name string) bool {
	t.Helper()
	for _, line := range strings.Split(model.View(), "\n") {
		if strings.Contains(line, name) {
			return strings.HasPrefix(line, "\x1b[2m") || strings.HasPrefix(line, "\x1b[7;2m")
		}
	}
	t.Fatalf("%q is not listed:\n%s", name, model.View())
	return false
}

func TestRowIsFaintFromTheStartOfAPendingEffectUntilItsResultHasLoaded(t *testing.T) {
	original := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.ANSI)
	t.Cleanup(func() { lipgloss.SetColorProfile(original) })
	rows := groceries()
	row := rows[0].(fakeRow)
	for name, command := range map[string]func() error{"succeeds": succeeds, "fails": func() error { return errorForTests }} {
		board := boardRefreshingRow(newRowSource(rows...), &reloader{current: map[string]Row{row.key: row}}, command)
		run := board.Actions[0].Run
		board.Actions[0].Run = func(selection Selection) Effect {
			effect := run(selection)
			effect.Pending = true
			return effect
		}
		model := modelForBoard(t, board)

		_, running := model.Update(plugintest.KeyMessage("x"))
		selected := drawnFaint(t, model, row.name)
		model.Update(loadedMessage{board: 0, generation: model.boards[0].loadGeneration, rows: rows})
		model.Update(plugintest.KeyMessage("down"))
		afterAnEarlierLoad := drawnFaint(t, model, row.name)
		plugintest.Settle(t, model, running)

		if !selected || !afterAnEarlierLoad || drawnFaint(t, model, row.name) {
			t.Errorf("%s: faint while selected = %v, after an earlier load = %v, once finished = %v",
				name, selected, afterAnEarlierLoad, drawnFaint(t, model, row.name))
		}
	}
}
