package agentsessions

import (
	"sync"
	"time"

	"github.com/ghmeier/operator/internal/plugin"
	"github.com/ghmeier/operator/internal/ui"
)

type replyWatcher struct {
	Provider
	publish func(events ...plugin.Event)
	since   time.Time

	mutex sync.Mutex
	seen  map[string]time.Time
}

func watchReplies(provider Provider, publish func(events ...plugin.Event), since time.Time) *replyWatcher {
	return &replyWatcher{Provider: provider, publish: publish, since: since, seen: map[string]time.Time{}}
}

func (watcher *replyWatcher) Sessions() ([]Session, error) {
	sessions, err := watcher.Provider.Sessions()
	if err == nil {
		watcher.publish(watcher.newReplies(sessions)...)
	}
	return sessions, err
}

func (watcher *replyWatcher) newReplies(sessions []Session) []plugin.Event {
	watcher.mutex.Lock()
	defer watcher.mutex.Unlock()
	var events []plugin.Event
	for _, session := range sessions {
		latest, known := watcher.seen[session.ID]
		if !known {
			latest = watcher.since
		}
		if reply := session.LastReply; reply.At.After(latest) {
			watcher.seen[session.ID] = reply.At
			events = append(events, replyEvent(session))
		}
	}
	return events
}

func replyEvent(session Session) plugin.Event {
	reply := session.LastReply
	detail := reply.Text
	if session.URL != "" {
		detail += "\n\nSession: " + session.URL
	}
	return plugin.Event{
		Board: pluginName, Kind: EventSessionReply, Summary: session.Name + ": " + ui.FirstLineOfText(reply.Text), Detail: detail, Time: reply.At,
		ID: session.ID + "@" + reply.At.UTC().Format(time.RFC3339Nano),
	}
}
