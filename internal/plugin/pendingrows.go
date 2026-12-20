package plugin

import (
	"maps"
	"math"
)

const whileTheCommandRuns = math.MaxInt

// pendingRows holds, for each row an effect marked as pending, the first load that shows what its command did.
type pendingRows map[string]int

func (pending pendingRows) commandStarted(key string) { pending[key] = whileTheCommandRuns }

func (pending pendingRows) commandFinished(key string, nextLoad int) {
	if _, found := pending[key]; found {
		pending[key] = nextLoad
	}
}

func (pending pendingRows) loaded(generation int) {
	maps.DeleteFunc(pending, func(_ string, firstLoad int) bool { return generation >= firstLoad })
}

func (board *boardState) pendingAmongVisible() map[int]bool {
	shown := map[int]bool{}
	for index, row := range board.visible {
		_, marked := board.pending[row.Key()]
		shown[index] = marked || (board.spec.Pending != nil && board.spec.Pending(row))
	}
	return shown
}
