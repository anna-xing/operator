package agentplans

import (
	"slices"

	"github.com/ghmeier/operator/internal/plugin"
	"github.com/ghmeier/operator/plugins/pullrequests"
)

const openLinkedPlanKey = "P"

func (settings settings) openLinkedPlanAction() plugin.Action {
	return plugin.Action{
		Key:   openLinkedPlanKey,
		Label: "plan",
		Applies: func(selection plugin.Selection) bool {
			return len(linkedDocsOf(selection)) > 0
		},
		Run: func(selection plugin.Selection) plugin.Effect {
			docs := linkedDocsOf(selection)
			if len(docs) == 1 {
				return settings.openLinkedDoc(selection, docs[0])
			}
			labels := docLabels(docs)
			return plugin.Effect{Choice: &plugin.Choice{
				Question: "Open which document?",
				Options:  plugin.UnkeyedOptions(labels),
				Menu:     true,
				Pick: func(label string) plugin.Effect {
					return settings.openLinkedDoc(selection, docs[slices.Index(labels, label)])
				},
			}}
		},
	}
}

func linkedDocsOf(selection plugin.Selection) linkedDocs {
	if selection.Data == nil {
		return nil
	}
	docs, _ := selection.Data(planColumn).(linkedDocs)
	return docs
}

func (settings settings) openLinkedDoc(selection plugin.Selection, doc Doc) plugin.Effect {
	repository := selection.Row.(pullrequests.Row).PullRequest.Repository.Name
	documentSelection, loaded := selection.On(BoardName, Row{Repository: repository, Doc: doc}.Key())
	if !loaded {
		return plugin.Effect{Notice: "The document is not loaded yet"}
	}
	return documentSelection.Open(newDocumentScreen(settings, documentSelection))
}

func docLabels(docs linkedDocs) []string {
	counts := map[string]int{}
	labels := make([]string, len(docs))
	for index, doc := range docs {
		labels[index] = doc.Type + ": " + doc.Title
		counts[labels[index]]++
	}
	for index, label := range labels {
		if counts[label] > 1 {
			labels[index] = label + " (" + docs[index].File + ")"
		}
	}
	return labels
}
