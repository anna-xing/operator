package plugin

import (
	"fmt"
	"slices"
)

type Opener func(selection Selection, value any) Screen

type pendingOpener struct {
	plugin string
	kind   string
	open   Opener
}

func (host *Host) AddOpener(kind string, open Opener) {
	host.openers = append(host.openers, pendingOpener{plugin: host.current, kind: kind, open: open})
}

func (host *Host) OpenerFor(kind string) (Opener, bool) {
	index := slices.IndexFunc(host.openers, func(added pendingOpener) bool { return added.kind == kind })
	if index < 0 {
		return nil, false
	}
	return host.openers[index].open, true
}

func (host *Host) validateOpeners() error {
	for index, added := range host.openers {
		if added.open == nil {
			return fmt.Errorf("plugin %q registers an opener for %q without a function", added.plugin, added.kind)
		}
		if first := slices.IndexFunc(host.openers, func(other pendingOpener) bool { return other.kind == added.kind }); first != index {
			return fmt.Errorf("plugins %q and %q both register an opener for %q", host.openers[first].plugin, added.plugin, added.kind)
		}
	}
	return nil
}
