package agentsessions

import (
	"path"
	"strings"
	"time"
)

type Status string

const (
	StatusIdle    Status = "idle"
	StatusBusy    Status = "busy"
	StatusBlocked Status = "blocked"
	StatusUnknown Status = "unknown"
)

type PullRequestReference struct {
	Repository string `json:"repository"`
	Number     int    `json:"number"`
}

type DocumentReference struct {
	// Repository is empty for a document in the session's own repository.
	Repository string `json:"repository"`
	File       string `json:"file"`
}

func (reference DocumentReference) String() string {
	if reference.Repository == "" {
		return reference.File
	}
	return reference.Repository + ":" + reference.File
}

type Reply struct {
	Text string
	At   time.Time
}

type ChatMessage struct {
	FromPerson bool
	// Sender names anyone but the person and the session's own agent, such as the agent that started it.
	Sender string
	Text   string
	At     time.Time
}

type ChatUpdate struct {
	Message *ChatMessage
	Status  Status
	Detail  string
}

type Session struct {
	ID   string
	Name string
	// Repository is "owner/name", or only the name when the provider knows no more than a local checkout.
	Repository   string
	Branch       string
	Status       Status
	LastActive   time.Time
	PullRequests []PullRequestReference
	Documents    []DocumentReference
	URL          string
	LastReply    Reply
}

func sameRepository(first, second string) bool {
	if !strings.Contains(first, "/") || !strings.Contains(second, "/") {
		return path.Base(first) == path.Base(second)
	}
	return first == second
}
