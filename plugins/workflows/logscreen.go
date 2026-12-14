package workflows

import (
	"slices"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/ghmeier/pr-tui/internal/plugin"
	"github.com/ghmeier/pr-tui/internal/ui"
)

const (
	contextLinesAboveStep  = 2
	contextLinesBelowError = 2
)

const logTabWidth = 4

type logLoadedMessage struct {
	jobID    int64
	sequence int
	job      Job
	lines    []LogLine
	err      error
}

type logScreen struct {
	provider     Provider
	run          Run
	job          Job
	selection    plugin.Selection
	loadsStarted int
	loading      bool
	failed       bool
	landed       bool
	lines        []LogLine
	errorLines   []int
	jumpedTo     int
	width        int
	height       int
	drawn        []string
	drawnKinds   []LogLineKind
	lineStarts   []int
	viewport     ui.Viewport
	mouse        ui.LineMouse
}

func newLogScreen(provider Provider, run Run, job Job, selection plugin.Selection) *logScreen {
	return &logScreen{
		provider: provider, run: run, job: job, selection: selection, loading: true, jumpedTo: -1, width: 120, height: 30,
	}
}

func (screen *logScreen) Init() tea.Cmd {
	return screen.load()
}

func (screen *logScreen) load() tea.Cmd {
	run, job := screen.run, screen.job
	screen.loadsStarted++
	sequence := screen.loadsStarted
	return func() tea.Msg {
		message := logLoadedMessage{jobID: job.ID, sequence: sequence, job: job}
		if !job.Status.finished() {
			jobs, err := screen.provider.Jobs(run)
			if err != nil {
				message.err = err
				return message
			}
			if index := slices.IndexFunc(jobs, func(listed Job) bool { return listed.ID == job.ID }); index >= 0 {
				message.job = jobs[index]
			}
			if !message.job.Status.finished() {
				return message
			}
		}
		message.lines, message.err = screen.provider.JobLog(run, message.job)
		return message
	}
}

func (screen *logScreen) rows() int {
	return max(screen.height-1, 1)
}

func (screen *logScreen) Update(message tea.Msg) (plugin.Screen, tea.Cmd) {
	next, command := screen.update(message)
	screen.viewport.Clamp(len(screen.drawn), screen.rows())
	return next, command
}

func (screen *logScreen) update(message tea.Msg) (plugin.Screen, tea.Cmd) {
	switch message := message.(type) {
	case logLoadedMessage:
		if message.jobID != screen.job.ID || message.sequence != screen.loadsStarted {
			return screen, nil
		}
		screen.loading = false
		screen.failed = message.err != nil
		if message.err != nil {
			return screen, screen.selection.Run(plugin.Effect{Notice: "Failed: " + ui.FirstLine(message.err)})
		}
		screen.job = message.job
		screen.show(message.lines)
	case tea.MouseMsg:
		return screen, screen.handleMouse(message)
	case tea.KeyMsg:
		return screen.handleKey(message.String())
	}
	return screen, nil
}

func (screen *logScreen) show(lines []LogLine) {
	screen.lines = lines
	screen.errorLines = nil
	for index, line := range lines {
		if line.Kind == LogLineError {
			screen.errorLines = append(screen.errorLines, index)
		}
	}
	screen.jumpedTo = -1
	screen.draw()
	screen.mouse.Selection.Clear()
	if !screen.landed && len(lines) > 0 {
		screen.landed = true
		screen.landOnStartingLine()
	}
}

func (screen *logScreen) landOnStartingLine() {
	if len(screen.errorLines) > 0 {
		screen.revealError(screen.errorLines[0])
		return
	}
	screen.viewport.Offset = max(0, screen.lineStarts[screen.failedStepLine()]-contextLinesAboveStep)
}

func (screen *logScreen) failedStepLine() int {
	for _, step := range screen.job.Steps {
		if step.Status != RunStatusFailed || step.StartedAt.IsZero() {
			continue
		}
		if index := slices.IndexFunc(screen.lines, func(line LogLine) bool { return !line.Time.Before(step.StartedAt) }); index >= 0 {
			return index
		}
	}
	return 0
}

func (screen *logScreen) revealError(line int) {
	screen.jumpedTo = line
	screen.viewport.Offset = max(0, screen.lineStarts[line]-(screen.rows()-1-contextLinesBelowError))
}

func (screen *logScreen) draw() {
	screen.drawn = screen.drawn[:0]
	screen.drawnKinds = screen.drawnKinds[:0]
	screen.lineStarts = screen.lineStarts[:0]
	for _, line := range screen.lines {
		screen.lineStarts = append(screen.lineStarts, len(screen.drawn))
		text := strings.ReplaceAll(line.Text, "\t", strings.Repeat(" ", logTabWidth))
		for _, wrapped := range strings.Split(ansi.Wrap(text, max(screen.width, 1), ""), "\n") {
			screen.drawn = append(screen.drawn, wrapped)
			screen.drawnKinds = append(screen.drawnKinds, line.Kind)
		}
	}
}

func logLineStyle(kind LogLineKind) lipgloss.Style {
	switch kind {
	case LogLineGroup:
		return ui.BoldStyle
	case LogLineError:
		return ui.RedStyle
	case LogLineWarning:
		return ui.YellowStyle
	case LogLineCommand, LogLineDebug:
		return ui.DimStyle
	}
	return ui.PlainStyle
}

func (screen *logScreen) lineAtDrawnRow(row int) int {
	return max(0, sort.SearchInts(screen.lineStarts, row+1)-1)
}

func (screen *logScreen) handleMouse(event tea.MouseMsg) tea.Cmd {
	if text, copied := screen.mouse.HandleScrolled(event, &screen.viewport, screen.rows(), screen.drawn); copied {
		return screen.selection.Run(plugin.Effect{Copy: text})
	}
	return nil
}

func (screen *logScreen) handleKey(key string) (plugin.Screen, tea.Cmd) {
	screen.mouse.Selection.Clear()
	switch key {
	case "k":
		key = "up"
	case "j":
		key = "down"
	}
	if screen.viewport.Scroll(key, len(screen.drawn), screen.rows()) {
		return screen, nil
	}
	switch key {
	case "esc", "q":
		return nil, nil
	case "e":
		return screen, screen.jumpToError(1)
	case "E":
		return screen, screen.jumpToError(-1)
	case "o":
		return screen, screen.selection.Run(openInBrowser(screen.urlToOpen()))
	case "r":
		screen.loading = true
		return screen, screen.load()
	}
	return screen, nil
}

func (screen *logScreen) urlToOpen() string {
	if screen.job.URL != "" {
		return screen.job.URL
	}
	return screen.run.URL
}

func (screen *logScreen) jumpToError(direction int) tea.Cmd {
	from := screen.referenceLine()
	index := -1
	for position, line := range screen.errorLines {
		if direction > 0 && line > from {
			index = position
			break
		}
		if direction < 0 && line < from {
			index = position
		}
	}
	if index < 0 {
		return screen.selection.Run(plugin.Effect{Notice: "No more errors"})
	}
	screen.revealError(screen.errorLines[index])
	return nil
}

func (screen *logScreen) referenceLine() int {
	if screen.jumpedTo >= 0 {
		start := screen.lineStarts[screen.jumpedTo]
		if start >= screen.viewport.Offset && start < screen.viewport.Offset+screen.rows() {
			return screen.jumpedTo
		}
	}
	if len(screen.lineStarts) == 0 {
		return 0
	}
	return screen.lineAtDrawnRow(screen.viewport.Offset)
}

func (screen *logScreen) Status() string {
	return screen.viewport.Position(len(screen.drawn), screen.rows())
}

func (screen *logScreen) Help() []string {
	return []string{"↑/↓", "scroll", "pgup/pgdn", "page", "e/E", "error", "o", "open", "r", "reload"}
}

func (screen *logScreen) View(width, height int) string {
	screen.height = height
	if width != screen.width {
		top := screen.lineAtDrawnRow(screen.viewport.Offset)
		screen.width = width
		if len(screen.lines) > 0 {
			screen.draw()
			screen.viewport.Offset = screen.lineStarts[top]
		}
	}
	header := ui.BoldStyle.Render(screen.run.Repository.FullName()+"  "+screen.job.Name) + "  " + screen.job.Status.mark() + " " + screen.job.Status.name()

	var body []string
	switch {
	case len(screen.lines) > 0:
		visible := screen.viewport.Visible(screen.drawn, screen.rows())
		body = make([]string, len(visible))
		for index, row := range visible {
			body[index] = logLineStyle(screen.drawnKinds[screen.viewport.Offset+index]).Render(row)
		}
		body = screen.mouse.Selection.Highlighted(body, screen.viewport.Offset, width)
	case screen.loading:
		body = []string{ui.DimStyle.Render("Loading log…")}
	case screen.failed:
		body = []string{ui.DimStyle.Render("The log failed to load.")}
	case !screen.job.Status.finished():
		body = []string{ui.DimStyle.Render("Logs are available once " + screen.job.Name + " finishes.")}
	default:
		body = []string{ui.DimStyle.Render("This log is empty.")}
	}
	return strings.Join(append([]string{header}, body...), "\n")
}
