package plugin

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/ghmeier/operator/internal/plugin/plugintest"
)

type openingThroughPantry struct {
	model     *Model
	screen    *fakeScreen
	pantry    Selection
	nested    *fakeScreen
	pantryKey string

	effectNotice string
	actionNotice string
}

func newOpeningThroughPantry(t *testing.T) *openingThroughPantry {
	t.Helper()
	opening := &openingThroughPantry{screen: &fakeScreen{title: "pantry details"}, nested: &fakeScreen{title: "nested"}, pantryKey: "apple-key", effectNotice: "pantry notice", actionNotice: "pantry action ran"}
	shop := groceryBoard(newRowSource(groceries()...))
	shop.Actions = []Action{{Key: "x", Run: func(selection Selection) Effect {
		pantry, found := selection.On("pantry", opening.pantryKey)
		if !found {
			t.Fatalf("the pantry row %q was not found", opening.pantryKey)
		}
		opening.pantry = pantry
		return pantry.Open(opening.screen)
	}}}
	pantry := groceryBoard(newRowSource(groceries()...))
	pantry.Name, pantry.Title = "pantry", "Pantry"
	pantry.Actions = []Action{
		{Key: "a", Run: func(Selection) Effect { return Effect{Notice: opening.actionNotice} }},
		{Key: "o", Run: func(selection Selection) Effect { return selection.Open(opening.nested) }},
	}
	opening.model = modelFor(t, boardPlugin("shop", shop), boardPlugin("larder", pantry))
	opening.screen.onKey = func(key string) (Screen, tea.Cmd, bool) {
		switch key {
		case "n":
			return opening.screen, opening.pantry.Run(Effect{Notice: opening.effectNotice}), true
		case "a":
			return opening.screen, opening.pantry.RunAction("a"), true
		case "o":
			return opening.screen, opening.pantry.RunAction("o"), true
		case "p":
			return opening.screen, opening.pantry.Run(Effect{Screen: opening.nested}), true
		}
		return nil, nil, false
	}
	plugintest.Press(t, opening.model, "x")
	return opening
}

func TestScreenOpenedThroughAnotherBoardsSelectionShowsInTheTabItWasOpenedFrom(t *testing.T) {
	opening := newOpeningThroughPantry(t)
	model := opening.model
	pantryIndex, _ := model.boardIndexOf("pantry")

	if screens := openScreens(model); len(screens) != 1 || screens[0] != opening.screen {
		t.Fatalf("the screen is not on the tab it was opened from: %v", screens)
	}
	if len(model.tabs[model.boards[pantryIndex].tab].screens) != 0 {
		t.Fatalf("the screen was added to the pantry's own tab")
	}
}

func TestScreenOpenedThroughAnotherBoardsSelectionRunsEffectsOnThatBoard(t *testing.T) {
	opening := newOpeningThroughPantry(t)
	model := opening.model
	pantryIndex, _ := model.boardIndexOf("pantry")

	plugintest.Press(t, model, "n")
	noticeOfEffect := model.boards[pantryIndex].notice
	plugintest.Press(t, model, "a")

	if noticeOfEffect != opening.effectNotice || model.boards[pantryIndex].notice != opening.actionNotice || model.boards[0].notice != "" {
		t.Fatalf("notices: pantry %q then %q, groceries %q", noticeOfEffect, model.boards[pantryIndex].notice, model.boards[0].notice)
	}
}

func TestScreenOpenedByAScreenOfAnotherBoardShowsOnTheVisibleTab(t *testing.T) {
	for name, key := range map[string]string{"by an effect": "p", "by an action of its board": "o"} {
		t.Run(name, func(t *testing.T) {
			opening := newOpeningThroughPantry(t)
			model := opening.model
			pantryIndex, _ := model.boardIndexOf("pantry")

			plugintest.Press(t, model, key)

			if screens := openScreens(model); len(screens) != 2 || screens[1] != opening.nested {
				t.Fatalf("the nested screen is not on the visible tab: %v", screens)
			}
			if len(model.tabs[model.boards[pantryIndex].tab].screens) != 0 {
				t.Fatalf("the nested screen was added to the pantry's own tab")
			}
		})
	}
}

func TestSelectionOnFindsRowsThatFiltersHideAndNothingForUnknownBoardsOrRows(t *testing.T) {
	var onShop Selection
	shop := groceryBoard(newRowSource(groceries()...))
	shop.Actions = []Action{{Key: "x", Run: func(selection Selection) Effect {
		onShop = selection
		return Effect{}
	}}}
	pantry := groceryBoard(newRowSource(groceries()...))
	pantry.Name = "pantry"
	pantry.Facets = []Facet{{Title: "Groups", Options: groupFacet().Options, Value: groupFacet().Value, Selected: []string{"fruit"}}}
	model := modelFor(t, boardPlugin("shop", shop), boardPlugin("larder", pantry))
	plugintest.Press(t, model, "x")
	hidden := vegetable("broccoli-key", "broccoli")

	tests := []struct {
		name, board, key string
		found            bool
	}{
		{"row hidden by filters", "pantry", hidden.Key(), true},
		{"unknown board", "missing", hidden.Key(), false},
		{"unknown row", "pantry", "missing-key", false},
	}
	for _, test := range tests {
		found := false
		if other, ok := onShop.On(test.board, test.key); ok {
			found = other.Row.(fakeRow).name == hidden.name
		}
		if found != test.found {
			t.Errorf("%s: found = %t, expected %t", test.name, found, test.found)
		}
	}
	pantryIndex, _ := model.boardIndexOf("pantry")
	if visible := model.boards[pantryIndex].visible; len(visible) != 2 {
		t.Fatalf("the pantry shows %v, expected the filter to hide %q", namesOf(visible...), hidden.name)
	}
}
