package plugin

import (
	"testing"

	"github.com/ghmeier/operator/internal/plugin/plugintest"
)

func TestBoardTakesMovementKeysThatArriveTogetherAsSeparateKeys(t *testing.T) {
	rows := manyRows(5)
	model := modelForBoard(t, groceryBoard(newRowSource(rows...)))

	plugintest.Press(t, model, "jjjk")

	if expected := rows[2].(fakeRow).name; selectedName(t, model) != expected {
		t.Fatalf("selected %q, expected %q", selectedName(t, model), expected)
	}
}
