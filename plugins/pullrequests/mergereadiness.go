package pullrequests

import (
	"sync"

	"github.com/ghmeier/operator/internal/plugin"
)

func (board *pullRequestBoard) loadCIStatuses(rows []plugin.Row) []plugin.Fetch {
	var repositories []Repository
	shown := map[Repository][]PullRequest{}
	for _, row := range rows {
		pr := row.(Row).PullRequest
		if _, seen := shown[pr.Repository]; !seen {
			repositories = append(repositories, pr.Repository)
		}
		shown[pr.Repository] = append(shown[pr.Repository], pr)
	}
	fetches := make([]plugin.Fetch, len(repositories))
	for index, repository := range repositories {
		fetches[index] = func() (map[string]any, error) { return ciStatuses(board.provider, repository, shown[repository]) }
	}
	return fetches
}

func ciStatuses(provider Provider, repository Repository, pullRequests []PullRequest) (map[string]any, error) {
	var ready map[string]bool
	var group sync.WaitGroup
	group.Go(func() {
		// A failed fetch loses all its values, so a failure here only leaves out the ready marks and keeps the CI states.
		ready, _ = provider.ReadyToMerge(repository, pullRequests)
	})
	states, err := provider.CIStates(repository)
	group.Wait()
	if err != nil {
		return nil, err
	}
	statuses := map[string]any{}
	for _, pr := range pullRequests {
		if state, found := states[pr.URL]; found {
			statuses[pr.URL] = CIStatus{State: state, ReadyToMerge: ready[pr.URL]}
		}
	}
	return statuses, nil
}
