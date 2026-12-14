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
		if step.StartedAt.IsZero() {
			continue
		}
		name = step.Name
		if (step.CompletedAt.IsZero() && !step.StartedAt.After(moment)) || step.CompletedAt.Add(time.Second).After(moment) {
			break
		}
	}
	return name
}

func excerpt(lines []LogLine, count int) string {
	end := len(lines)
	for index := len(lines) - 1; index >= 0; index-- {
		if lines[index].Kind == LogLineError {
			end = index + 1
			break
		}
	}
	lines = lines[max(0, end-count):end]
	texts := make([]string, len(lines))
	for index, line := range lines {
		texts[index] = line.Text
	}
	return strings.Join(texts, "\n")
}
