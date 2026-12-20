package pullrequests

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/ghmeier/operator/internal/plugin"
)

func updateWithEachKey(screen plugin.Screen, keys []tea.KeyMsg) (plugin.Screen, tea.Cmd) {
	var commands []tea.Cmd
	for _, key := range keys {
		next, command := screen.Update(key)
		commands = append(commands, command)
		if next == nil {
			return nil, tea.Batch(commands...)
		}
		screen = next
	}
	return screen, tea.Batch(commands...)
}
