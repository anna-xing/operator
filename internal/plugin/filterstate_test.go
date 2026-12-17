package plugin

import (
	"slices"
	"testing"

	"github.com/ghmeier/operator/internal/plugin/plugintest"
)

func filterSession(t *testing.T, rows []Row, facets ...Facet) *Model {
	t.Helper()
	host, err := buildHostAt(t, testConfigurationPath, `plugins = ["fake"]`+"\n", boardPlugin("fake", boardWithFacets(rows, facets...)))
	if err != nil {
		t.Fatal(err)
	}
	model, err := host.InteractiveModel()
	if err != nil {
		t.Fatal(err)
	}
	plugintest.Start(t, model)
	return model
}

func namesWhere(rows []Row, keep func(row fakeRow) bool) []string {
	var names []string
	for _, row := range rows {
		if keep(row.(fakeRow)) {
			names = append(names, row.(fakeRow).name)
		}
	}
	return names
}

func TestFiltersChosenBeforeARestartAreAppliedAfterIt(t *testing.T) {
	cases := map[string]struct {
		facet Facet
		keys  []string
		keep  func(row fakeRow) bool
	}{
		"fixed options with several choices": {facet: groupFacet(), keys: []string{"f", "1"}, keep: func(row fakeRow) bool { return row.group != "fruit" }},
		"single choice":                      {facet: sizeFacet("s"), keys: []string{"f", "2"}, keep: func(row fakeRow) bool { return sizeOf(row) == "large" }},
		"options from rows":                  {facet: groupFacetFromRows(), keys: []string{"f", "1"}, keep: func(row fakeRow) bool { return row.group != "fruit" }},
	}

	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			useStateDirectory(t)
			rows := groceries()
			plugintest.Press(t, filterSession(t, rows, test.facet), test.keys...)

			restarted := filterSession(t, rows, test.facet)

			expected := namesWhere(rows, test.keep)
			if len(expected) == 0 || len(expected) == len(rows) {
				t.Fatalf("the fixture must separate the chosen rows from the others: %v", expected)
			}
			if got := visibleNames(restarted); !slices.Equal(got, expected) {
				t.Fatalf("visible = %v, expected %v", got, expected)
			}
		})
	}
}

func TestOptionFromRowsThatFirstAppearsAfterARestartStartsSelected(t *testing.T) {
	useStateDirectory(t)
	rows := groceries()
	plugintest.Press(t, filterSession(t, rows, groupFacetFromRows()), "f", "2")
	dairy := fakeRow{key: "milk-key", name: "milk", group: "dairy"}

	restarted := filterSession(t, append(slices.Clone(rows), dairy), groupFacetFromRows())

	expected := namesOf(rows[0], rows[2], dairy)
	if got := visibleNames(restarted); !slices.Equal(got, expected) {
		t.Fatalf("visible = %v, expected %v", got, expected)
	}
}

func TestFilterWhoseSavedOptionsAreAllGoneFromTheConfigurationShowsItsDefaults(t *testing.T) {
	useStateDirectory(t)
	rows := groceries()
	plugintest.Press(t, filterSession(t, rows, groupFacet()), "f", "1")
	onlyFruit := groupFacet()
	onlyFruit.Options = onlyFruit.Options[:1]

	restarted := filterSession(t, rows, onlyFruit)

	expected := namesOf(rows[0], rows[2])
	if got := visibleNames(restarted); !slices.Equal(got, expected) {
		t.Fatalf("visible = %v, expected %v", got, expected)
	}
}

func TestFilterGivenForThisRunIgnoresTheSavedChoiceAndLeavesItInTheFile(t *testing.T) {
	useStateDirectory(t)
	rows := groceries()
	plugintest.Press(t, filterSession(t, rows, groupFacet(), sizeFacet("s")), "f", "2", "4")
	given := groupFacet()
	given.Selected = []string{"vegetable"}
	given.GivenForThisRun = true

	withFlag := filterSession(t, rows, given, sizeFacet("s"))
	shownWithFlag := slices.Clone(visibleNames(withFlag))
	plugintest.Press(t, withFlag, "f", "3")
	withoutFlag := filterSession(t, rows, groupFacet(), sizeFacet("s"))

	if expected := namesOf(rows[1]); !slices.Equal(shownWithFlag, expected) {
		t.Fatalf("visible with the flag = %v, expected %v", shownWithFlag, expected)
	}
	if expected := namesOf(rows[0]); !slices.Equal(visibleNames(withoutFlag), expected) {
		t.Fatalf("visible after the flag run = %v, expected %v", visibleNames(withoutFlag), expected)
	}
}
