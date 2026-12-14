package workflows

import (
	"strings"
	"time"
)

const (
	defaultJobLogLines = 100
	maximumJobLogLines = 1000
)

func stepAt(steps []Step, moment time.Time) string {
	name := ""
	for _, step := range steps {
		if !step.StartedAt.IsZero() && !step.StartedAt.After(moment) {
			name = step.Name
		}
	}
	return name
}

func lastLines(lines []LogLine, count int) string {
	lines = lines[max(0, len(lines)-count):]
	texts := make([]string, len(lines))
	for index, line := range lines {
		texts[index] = line.Text
	}
	return strings.Join(texts, "\n")
}
