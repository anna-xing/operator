package plugin

import (
	"testing"
)

func openerPlugin(name, kind string, open func(Selection, any) Screen) fakePlugin {
	return fakePlugin{name: name, setup: func(host *Host) error {
		host.AddOpener(kind, open)
		return nil
	}}
}

func TestOpenerForFindsAnOpenerRegisteredByAPluginSetUpLater(t *testing.T) {
	const kind = "recipe"
	shown := &fakeScreen{title: "a recipe"}
	asking := fakePlugin{name: "asking", setup: func(host *Host) error {
		host.AddBoard(groceryBoard(newRowSource(groceries()...)))
		return nil
	}}
	showing := openerPlugin("showing", kind, func(Selection, any) Screen { return shown })

	host, err := buildHost(t, `plugins = ["asking", "showing"]`, asking, showing)
	if err != nil {
		t.Fatal(err)
	}
	open, found := host.OpenerFor(kind)
	var screen Screen
	if found {
		screen = open(Selection{}, nil)
	}

	if screen != shown {
		t.Fatalf("found = %t, screen = %v, expected %v", found, screen, shown)
	}
}

func TestNewHostRejectsTwoOpenersForTheSameKind(t *testing.T) {
	const kind = "recipe"
	open := func(Selection, any) Screen { return nil }
	first, second := openerPlugin("first", kind, open), openerPlugin("second", kind, open)

	_, err := buildHost(t, `plugins = ["first", "second"]`, first, second)

	assertRejectedNamingTheFileOnce(t, err, first.name, second.name, kind)
}
