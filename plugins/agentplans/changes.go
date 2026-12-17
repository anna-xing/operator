package agentplans

import (
	"cmp"
	"slices"

	"github.com/ghmeier/operator/internal/plugin"
	"github.com/ghmeier/operator/plugins/pullrequests"
)

const changesKey = "d"

func changesAction(openerFor func(kind string) (plugin.Opener, bool)) plugin.Action {
	return plugin.Action{
		Key:   changesKey,
		Label: "changes",
		Applies: func(selection plugin.Selection) bool {
			_, canShow := openerFor(pullrequests.ChangeSetKind)
			changes := changesOf(selection)
			return canShow && len(changes.PullRequests)+len(changes.Branches) > 0
		},
		Run: func(selection plugin.Selection) plugin.Effect {
			open, canShow := openerFor(pullrequests.ChangeSetKind)
			if !canShow {
				return plugin.Effect{Notice: "Nothing can show the changes of a plan"}
			}
			changes := changesOf(selection)
			pullRequests := slices.Clone(changes.PullRequests)
			slices.SortFunc(pullRequests, func(left, right pullrequests.PullRequest) int { return cmp.Compare(left.Number, right.Number) })
			row := selection.Row.(Row)
			changeSet := pullrequests.ChangeSet{Title: row.Doc.Title, PullRequests: pullRequests}
			for _, link := range changes.Branches {
				changeSet.Branches = append(changeSet.Branches, pullrequests.BranchChanges{
					Repository: pullrequests.Repository{Name: row.Repository},
					Branch:     link.Branch,
					Commit:     link.Commit,
					Diff:       func() (string, error) { return readBranchDiff(row.Checkout, link.Branch, link.Commit) },
				})
			}
			return selection.Open(open(selection, changeSet))
		},
	}
}

func changesOf(selection plugin.Selection) documentChanges {
	if selection.Data == nil {
		return documentChanges{}
	}
	changes, _ := selection.Data(pullRequestsColumn).(documentChanges)
	return changes
}
