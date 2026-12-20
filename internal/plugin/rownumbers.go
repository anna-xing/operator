package plugin

import (
	"fmt"
	"strconv"

	"github.com/ghmeier/operator/internal/ui"
)

func rowNumberCell(rowIndex, rowCount int) []ui.Segment {
	return []ui.Segment{{Text: fmt.Sprintf("%*d", len(strconv.Itoa(rowCount)), rowIndex+1), Style: ui.DimStyle}}
}

func (m *Model) digitsGoToRows() bool {
	return m.rowNumbers && m.visibleScreen() == nil
}

func (m *Model) typedRowStatus() string {
	return ui.KeyStyle.Render(fmt.Sprintf("Row %d", m.typedRow)) + "  " + ui.HelpLine("j/k", "go to it", "esc", "cancel")
}
