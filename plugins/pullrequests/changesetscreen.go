package pullrequests

import (
	"fmt"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/ghmeier/operator/internal/plugin"
	"github.com/ghmeier/operator/internal/ui"
)

const ChangeSetKind = "change set"

type ChangeSet struct {
	Title        string
	PullRequests []PullRequest
}

const fileIndent = "  "

var keysForTheCurrentDiff = []string{"s", "left", "right", "c", "up", "down", "pgup", "b", "pgdown", " ", "home", "end"}

type entryKind int

const (
	headingEntry entryKind = iota
	fileEntry
	placeholderEntry
)

type listEntry struct {
	kind entryKind
	part int
	file int
}

type measuredList struct {
	width   int
	version int
}

type changeSetScreen struct {
	measured   measuredList
	widest     int
	board      *pullRequestBoard
	title      string
	selection  plugin.Selection
	parts      []*diffScreen
	current    int
	moved      bool
	width      int
	height     int
	listOffset int
}

func (board *pullRequestBoard) openChangeSet(selection plugin.Selection, value any) plugin.Screen {
	changeSet, _ := value.(ChangeSet)
	screen := &changeSetScreen{board: board, title: changeSet.Title, selection: selection, width: 120, height: 30}
	for _, pr := range changeSet.PullRequests {
		part := board.newDiffScreenFor(pr, nil, selection)
		part.sharedList = &fileListSurface{width: screen.fileListWidth, lines: screen.fileListLines}
		screen.parts = append(screen.parts, part)
	}
	return screen
}

func (screen *changeSetScreen) Init() tea.Cmd {
	commands := make([]tea.Cmd, len(screen.parts))
	for index, part := range screen.parts {
		commands[index] = part.Init()
	}
	return tea.Batch(commands...)
}

func (screen *changeSetScreen) currentPart() *diffScreen {
	return screen.parts[screen.current]
}

func (screen *changeSetScreen) Update(message tea.Msg) (plugin.Screen, tea.Cmd) {
	switch message := message.(type) {
	case tea.KeyMsg:
		return screen.handleKey(message)
	case tea.MouseMsg:
		return screen.handleMouse(message)
	}
	var commands []tea.Cmd
	for _, part := range screen.parts {
		_, command := part.Update(message)
		commands = append(commands, command)
	}
	screen.settle()
	return screen, tea.Batch(commands...)
}

func (screen *changeSetScreen) settle() {
	if screen.moved && len(screen.currentPart().files) > 0 {
		return
	}
	for index, part := range screen.parts {
		if len(part.files) > 0 {
			screen.current = index
			return
		}
	}
}

func (screen *changeSetScreen) handleKey(message tea.KeyMsg) (plugin.Screen, tea.Cmd) {
	key := message.String()
	switch {
	case key == "esc" || key == "q":
		return screen.close()
	case len(screen.parts) == 0:
	case key == "j":
		screen.moveFile(1)
	case key == "k":
		screen.moveFile(-1)
	case key == "o":
		return screen, screen.selection.Run(openInBrowser(screen.currentPart().pullRequest))
	case slices.Contains(keysForTheCurrentDiff, key):
		return screen.forwardToCurrentPart(message)
	}
	return screen, nil
}

func (screen *changeSetScreen) forwardToCurrentPart(message tea.Msg) (plugin.Screen, tea.Cmd) {
	screen.moved = true
	_, command := screen.currentPart().Update(message)
	return screen, command
}

func (screen *changeSetScreen) close() (plugin.Screen, tea.Cmd) {
	for _, part := range screen.parts {
		part.close()
	}
	return nil, nil
}

func (screen *changeSetScreen) files() []listEntry {
	var files []listEntry
	for _, entry := range screen.entries() {
		if entry.kind == fileEntry {
			files = append(files, entry)
		}
	}
	return files
}

func (screen *changeSetScreen) entries() []listEntry {
	var entries []listEntry
	for index, part := range screen.parts {
		entries = append(entries, listEntry{kind: headingEntry, part: index})
		for file := range part.files {
			entries = append(entries, listEntry{kind: fileEntry, part: index, file: file})
		}
		if len(part.files) == 0 {
			entries = append(entries, listEntry{kind: placeholderEntry, part: index})
		}
	}
	return entries
}

func (screen *changeSetScreen) cursorEntry() listEntry {
	return listEntry{kind: fileEntry, part: screen.current, file: screen.currentPart().fileCursor}
}

func (screen *changeSetScreen) moveFile(step int) {
	files := screen.files()
	index := slices.Index(files, screen.cursorEntry())
	if index < 0 || len(files) == 0 {
		return
	}
	target := files[max(0, min(index+step, len(files)-1))]
	screen.selectFile(target.part, target.file)
}

func (screen *changeSetScreen) selectFile(part, file int) {
	screen.currentPart().drag = nil
	screen.current, screen.moved = part, true
	screen.currentPart().selectFile(file)
}

func (screen *changeSetScreen) handleMouse(event tea.MouseMsg) (plugin.Screen, tea.Cmd) {
	if len(screen.parts) == 0 {
		return screen, nil
	}
	if event.Button == tea.MouseButtonLeft && event.Action == tea.MouseActionPress && event.X < screen.fileListWidth() {
		if row, onBody := screen.currentPart().bodyRow(event.Y); onBody {
			screen.pressList(screen.listOffset + row)
		}
		return screen, nil
	}
	return screen.forwardToCurrentPart(event)
}

func (screen *changeSetScreen) pressList(index int) {
	entries := screen.entries()
	if index >= len(entries) {
		return
	}
	entry := entries[index]
	switch {
	case entry.kind == fileEntry:
		screen.selectFile(entry.part, entry.file)
	case entry.kind == headingEntry && len(screen.parts[entry.part].files) > 0:
		screen.selectFile(entry.part, 0)
	}
}

func headingText(pr PullRequest) string {
	return fmt.Sprintf("#%d %s", pr.Number, pr.Title)
}

func (screen *changeSetScreen) fileListWidth() int {
	return screen.currentPart().limitFileListWidth(screen.widestListEntry())
}

func (screen *changeSetScreen) widestListEntry() int {
	version := 0
	for _, part := range screen.parts {
		version += part.dataVersion
	}
	measured := measuredList{width: screen.width, version: version}
	if screen.measured == measured {
		return screen.widest
	}
	widest := 0
	for _, part := range screen.parts {
		widest = max(widest, lipgloss.Width(headingText(part.pullRequest)))
		for _, file := range part.files {
			widest = max(widest, lipgloss.Width(fileIndent+ui.PlainText(file.listSegments(screen.width-len(fileIndent)))))
		}
	}
	screen.measured, screen.widest = measured, widest
	return widest
}

func (screen *changeSetScreen) fileListLines(width int) []string {
	entries := screen.entries()
	rows := screen.currentPart().diffRows()
	selected := slices.Index(entries, screen.cursorEntry())
	if selected >= 0 {
		screen.listOffset = min(screen.listOffset, selected)
		screen.listOffset = max(screen.listOffset, selected-rows+1)
	}
	screen.listOffset = max(0, min(screen.listOffset, len(entries)-rows))
	lines := make([]string, rows)
	for row := range lines {
		lines[row] = strings.Repeat(" ", width)
		if index := screen.listOffset + row; index < len(entries) {
			lines[row] = screen.listLine(entries[index], index == selected, width)
		}
	}
	return lines
}

func (screen *changeSetScreen) listLine(entry listEntry, selected bool, width int) string {
	part := screen.parts[entry.part]
	switch entry.kind {
	case headingEntry:
		style := ui.BoldStyle
		if part.pullRequest.Merged {
			style = ui.DimStyle
		}
		return ui.Fit(style.Render(headingText(part.pullRequest)), width)
	case placeholderEntry:
		return ui.Fit(ui.DimStyle.Render(fileIndent+screen.placeholder(part)), width)
	}
	segments := part.files[entry.file].listSegments(width - len(fileIndent))
	if selected {
		return ui.SelectedStyle.Render(ui.Fit(fileIndent+ui.PlainText(segments), width))
	}
	return ui.Fit(fileIndent+ui.StyledText(segments), width)
}

func (screen *changeSetScreen) placeholder(part *diffScreen) string {
	switch {
	case part.loading:
		return "Loading…"
	case part.loadError != nil:
		return ui.FirstLine(part.loadError)
	}
	return "No changes."
}

func (screen *changeSetScreen) View(width, height int) string {
	screen.width, screen.height = width, height
	if len(screen.parts) == 0 {
		return ui.BoldStyle.Render(screen.title) + "\n" + ui.DimStyle.Render("No pull requests.")
	}
	for _, part := range screen.parts {
		part.width, part.height = width, height
	}
	part := screen.currentPart()
	part.keepPositionVisible()
	header := ui.BoldStyle.Render(screen.title) + "  " + part.pullRequest.Label() + "  " + part.pullRequest.Title
	if part.refreshing {
		header += ui.DimStyle.Render("  Refreshing…")
	}
	return strings.Join(append([]string{header}, part.body()...), "\n")
}

func (screen *changeSetScreen) Status() string {
	files := screen.files()
	if len(files) == 0 {
		return ""
	}
	position := slices.Index(files, screen.cursorEntry())
	return fmt.Sprintf("file %d of %d · pull request %d of %d", position+1, len(files), screen.current+1, len(screen.parts))
}

func (screen *changeSetScreen) Help() []string {
	if len(screen.parts) == 0 {
		return []string{"↑/↓", "line", "j/k", "file", "pgup/pgdn", "page"}
	}
	return append(screen.currentPart().navigationHelp(), "o", "open")
}
