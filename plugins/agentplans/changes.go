package agentplans

import (
	"cmp"
	"slices"

	"github.com/ghmeier/operator/internal/plugin"
	"github.com/ghmeier/operator/plugins/pullrequests"
)

const changesKey = "d"

type openerLookup func(kind string) (func(selection plugin.Selection, value any) plugin.Screen, bool)

func changesAction(openerFor openerLookup) plugin.Action {
	return plugin.Action{
		Key:   changesKey,
		Label: "changes",
		Applies: func(selection plugin.Selection) bool {
			_, canShow := openerFor(pullrequests.ChangeSetKind)
			return canShow && len(pullRequestsOf(selection)) > 0
		},
		Run: func(selection plugin.Selection) plugin.Effect {
			open, canShow := openerFor(pullrequests.ChangeSetKind)
			if !canShow {
				return plugin.Effect{Notice: "Nothing can show the changes of a plan"}
			}
			pullRequests := slices.Clone(pullRequestsOf(selection))
			slices.SortFunc(pullRequests, func(left, right pullrequests.PullRequest) int { return cmp.Compare(left.Number, right.Number) })
			changeSet := pullrequests.ChangeSet{Title: selection.Row.(Row).Doc.Title, PullRequests: pullRequests}
			return selection.Open(open(selection, changeSet))
		},
	}
}

func pullRequestsOf(selection plugin.Selection) documentPullRequests {
	if selection.Data == nil {
		return nil
	}
	pullRequests, _ := selection.Data(pullRequestsColumn).(documentPullRequests)
	return pullRequests
}
