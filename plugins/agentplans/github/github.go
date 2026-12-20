package github

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/ghmeier/operator/internal/origin"
	"github.com/ghmeier/operator/internal/shell"
	"github.com/ghmeier/operator/plugins/agentplans"
)

const concurrentLookups = 4

func init() {
	agentplans.RegisterProvider("github", func() (agentplans.Provider, error) { return provider{}, nil })
}

type provider struct{}

// GitHub answers 404 or 422 for a commit it does not have, such as one never pushed; gh puts the status only in its message.
func isNoSuchCommit(err error) bool {
	message := err.Error()
	return strings.Contains(message, "HTTP 404") || strings.Contains(message, "HTTP 422")
}

func (provider) Logins(directory string, commitByEmail map[string]string) (map[string]string, error) {
	repository, err := origin.Repository(directory)
	if err != nil {
		return nil, err
	}
	emails := make([]string, 0, len(commitByEmail))
	for email := range commitByEmail {
		emails = append(emails, email)
	}
	slices.Sort(emails)

	var waiting sync.WaitGroup
	slots := make(chan struct{}, concurrentLookups)
	logins := make([]string, len(emails))
	failures := make([]error, len(emails))
	for index, email := range emails {
		waiting.Add(1)
		slots <- struct{}{}
		go func() {
			defer func() { <-slots; waiting.Done() }()
			output, err := shell.Run("gh", "api", "repos/"+repository+"/commits/"+commitByEmail[email], "--jq", ".author.login")
			if err != nil {
				if isNoSuchCommit(err) {
					return
				}
				failures[index] = fmt.Errorf("cannot look up the author of commit %s: %w", commitByEmail[email], err)
				return
			}
			// GitHub answers null when it cannot match the commit author to an account.
			login := strings.TrimSpace(string(output))
			if login != "null" {
				logins[index] = login
			}
		}()
	}
	waiting.Wait()
	loginByEmail := map[string]string{}
	for index, email := range emails {
		if logins[index] != "" {
			loginByEmail[email] = logins[index]
		}
	}
	return loginByEmail, errors.Join(failures...)
}
