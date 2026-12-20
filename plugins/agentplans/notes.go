package agentplans

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"
)

type note struct {
	Hash    string
	Doc     string
	Author  string
	Written time.Time
	Text    string
}

type noteListing struct {
	Entries []struct {
		Hash   string    `json:"hash"`
		Date   time.Time `json:"date"`
		Author string    `json:"author"`
		Doc    string    `json:"doc"`
		Text   string    `json:"text"`
	} `json:"entries"`
}

func (checkout checkout) notes(doc string, limit int) ([]note, error) {
	arguments := []string{"log"}
	if doc != "" {
		arguments = append(arguments, doc)
	}
	arguments = append(arguments, "--json", "-n", strconv.Itoa(limit))
	output, err := checkout.run(arguments...)
	if err != nil {
		return nil, err
	}
	var parsed noteListing
	if err := json.Unmarshal(output, &parsed); err != nil {
		return nil, fmt.Errorf("cannot read the output of %s log: %w", checkout.source.command[0], err)
	}
	notes := make([]note, len(parsed.Entries))
	for index, entry := range parsed.Entries {
		notes[index] = note{Hash: entry.Hash, Doc: entry.Doc, Author: entry.Author, Written: entry.Date, Text: entry.Text}
	}
	return notes, nil
}
