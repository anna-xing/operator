package plugin

import (
	"strings"
	"testing"

	"github.com/ghmeier/operator/internal/plugin/plugintest"
)

func numberedModel(t *testing.T, names string, plugins ...Plugin) *Model {
	t.Helper()
	host, err := buildHost(t, "plugins = ["+names+"]\nrow_numbers = true\n", plugins...)
	if err != nil {
		t.Fatal(err)
	}
	model := host.Model()
	plugintest.Start(t, model)
	return model
}

func TestRowNumbersCountTheVisibleRowsAndAlignRight(t *testing.T) {
	model := numberedModel(t, `"fake"`, boardPlugin("fake", groceryBoard(newRowSource(manyRows(12)...))))

	rows := tableLines(model)[1:]

	if !strings.HasPrefix(rows[0], " 1  ") || !strings.HasPrefix(rows[11], "12  ") {
		t.Fatalf("rows start with %q and %q", rows[0], rows[11])
	}
}

func TestANumberBeforeAMovementKeyGoesToTheRowWithThatNumber(t *testing.T) {
	rows := manyRows(12)
	for _, example := range []struct {
		keys     []string
		expected int
	}{
		{[]string{"1", "0", "j"}, 10},
		{[]string{"end", "3", "k"}, 3},
		{[]string{"4", "down"}, 4},
		{[]string{"11j"}, 11},
		{[]string{"9", "9", "j"}, len(rows)},
		{[]string{"5", "esc", "j"}, 2},
	} {
		model := numberedModel(t, `"fake"`, boardPlugin("fake", groceryBoard(newRowSource(rows...))))

		plugintest.Press(t, model, example.keys...)

		if expected := rows[example.expected-1].(fakeRow).name; selectedName(t, model) != expected {
			t.Errorf("after %v: selected %q, expected %q", example.keys, selectedName(t, model), expected)
		}
	}
}

func TestStatusLineShowsTheRowNumberBeingTyped(t *testing.T) {
	model := numberedModel(t, `"fake"`, boardPlugin("fake", groceryBoard(newRowSource(manyRows(12)...))))

	plugintest.Press(t, model, "1", "2")

	if !strings.Contains(statusLine(model), "Row 12") {
		t.Fatalf("status line = %q", statusLine(model))
	}
}

func TestDigitsGoToRowsInsteadOfTabsWhenRowsAreNumbered(t *testing.T) {
	boards := twoBoards(newRowSource(groceries()...), newRowSource(groceries()...))
	model := numberedModel(t, `"shop", "larder"`, boards...)

	plugintest.Press(t, model, "2", "j")

	if model.currentTab() != 0 || selectedName(t, model) != "broccoli" || strings.Contains(lines(model)[0], "2 Pantry") {
		t.Fatalf("tab %d, selected %q, tab bar %q", model.currentTab(), selectedName(t, model), lines(model)[0])
	}
}

func TestDigitsGoToTabsFromAnOpenScreenWhenRowsAreNumbered(t *testing.T) {
	var selection Selection
	screen := &fakeScreen{title: "details"}
	second := groceryBoard(newRowSource(groceries()...))
	second.Name, second.Title = "pantry", "Pantry"
	model := numberedModel(t, `"shop", "larder"`, boardPlugin("shop", boardOpeningScreen(&selection, screen)), boardPlugin("larder", second))
	plugintest.Press(t, model, "x")
	tabBar := lines(model)[0]

	plugintest.Press(t, model, "2")

	if model.currentTab() != 1 || !strings.Contains(tabBar, "2 Pantry") {
		t.Fatalf("tab %d, tab bar over the screen %q", model.currentTab(), tabBar)
	}
}
