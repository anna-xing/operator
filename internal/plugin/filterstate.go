package plugin

import (
	"encoding/json"
	"maps"
	"os"
	"slices"
	"sync"

	tea "github.com/charmbracelet/bubbletea"
)

type savedFacets map[string]map[string]bool

type filterStateDocument struct {
	Filters map[string]savedFacets `json:"filters"`
}

type filterStateFile struct {
	path   string
	mutex  sync.Mutex
	boards map[string]savedFacets
	writer stateWriter
}

func openFilterStateFile(configurationPath string) *filterStateFile {
	path, err := stateFilePath("filters", configurationPath)
	if err != nil {
		return nil
	}
	file := &filterStateFile{path: path, boards: map[string]savedFacets{}}
	file.writer.write = file.write
	text, err := os.ReadFile(path)
	if err != nil {
		return file
	}
	var document filterStateDocument
	if err := json.Unmarshal(text, &document); err == nil {
		for name, facets := range document.Filters {
			if facets != nil {
				file.boards[name] = facets
			}
		}
	}
	return file
}

func (file *filterStateFile) saved(boardName string) savedFacets {
	file.mutex.Lock()
	defer file.mutex.Unlock()
	return file.boards[boardName]
}

func (file *filterStateFile) remember(boardName string, facets []facetState) tea.Cmd {
	file.mutex.Lock()
	entry := maps.Clone(file.boards[boardName])
	if entry == nil {
		entry = savedFacets{}
	}
	for _, state := range facets {
		if !state.facet.GivenForThisRun {
			entry[state.facet.Title] = maps.Clone(state.selected)
		}
	}
	file.boards[boardName] = entry
	file.mutex.Unlock()
	return file.writer.changed()
}

func (file *filterStateFile) write() {
	file.mutex.Lock()
	boards := maps.Clone(file.boards)
	file.mutex.Unlock()
	_ = WriteStateFile(file.path, filterStateDocument{Filters: boards})
}

func (m *Model) rememberFilters(configurationPath string) {
	if !slices.ContainsFunc(m.boards, func(board *boardState) bool { return len(board.facets) > 0 }) {
		return
	}
	m.filtersFile = openFilterStateFile(configurationPath)
	if m.filtersFile == nil {
		return
	}
	m.shutdowns = append(m.shutdowns, m.filtersFile.writer.writeIfUnwritten)
	for _, board := range m.boards {
		saved := m.filtersFile.saved(board.spec.Name)
		for index := range board.facets {
			if !board.facets[index].facet.GivenForThisRun {
				board.facets[index].restore(saved[board.facets[index].facet.Title])
			}
		}
	}
}

func (state *facetState) restore(saved map[string]bool) {
	switch {
	case len(saved) == 0:
	case state.facet.Single:
		state.restoreSingle(saved)
	case state.facet.OptionsFromRows:
		state.selected = maps.Clone(saved)
	default:
		state.restoreFixed(saved)
	}
}

func (state *facetState) restoreSingle(saved map[string]bool) {
	var chosen []string
	for value, on := range saved {
		if on && (state.facet.OptionsFromRows || state.hasFixedOption(value)) {
			chosen = append(chosen, value)
		}
	}
	if len(chosen) == 1 {
		state.selected = map[string]bool{chosen[0]: true}
	}
}

func (state *facetState) restoreFixed(saved map[string]bool) {
	restored := maps.Clone(state.selected)
	for _, option := range state.fixedOptions {
		if value, found := saved[option.Value]; found {
			restored[option.Value] = value
		}
	}
	if !anySelected(restored) && anySelected(saved) {
		return
	}
	state.selected = restored
}

func anySelected(selected map[string]bool) bool {
	for _, on := range selected {
		if on {
			return true
		}
	}
	return false
}

func (state *facetState) hasFixedOption(value string) bool {
	return slices.ContainsFunc(state.fixedOptions, func(option FacetOption) bool { return option.Value == value })
}

func (m *Model) saveFilters(board *boardState) tea.Cmd {
	if m.filtersFile == nil {
		return nil
	}
	return m.filtersFile.remember(board.spec.Name, board.facets)
}
