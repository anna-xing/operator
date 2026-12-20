package plugin

import (
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// Bubble Tea delivers characters that arrive together, such as from a held key, as one message.
func KeysTypedTogether(message tea.Msg) []tea.KeyMsg {
	burst, isKey := message.(tea.KeyMsg)
	if !isKey || burst.Type != tea.KeyRunes || burst.Paste || burst.Alt || len(burst.Runes) < 2 {
		return nil
	}
	keys := make([]tea.KeyMsg, len(burst.Runes))
	for index, character := range burst.Runes {
		keys[index] = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{character}}
	}
	return keys
}

func (m *Model) cursorKeysTypedTogether(message tea.Msg) []tea.KeyMsg {
	keys := KeysTypedTogether(message)
	onRows := m.mode == boardMode && len(m.shownScreens()) == 0 && m.current().screen == nil
	if !onRows || slices.ContainsFunc(keys, func(key tea.KeyMsg) bool { return !strings.Contains("0123456789jk", key.String()) }) {
		return nil
	}
	return keys
}
