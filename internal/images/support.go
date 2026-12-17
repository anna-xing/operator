package images

import "slices"

var graphicsTerminals = []string{"xterm-kitty", "xterm-ghostty"}

func Supported(lookup func(name string) (string, bool)) bool {
	set := func(name string) bool {
		value, found := lookup(name)
		return found && value != ""
	}
	if set("TMUX") || set("SSH_CONNECTION") {
		return false
	}
	terminal, _ := lookup("TERM")
	program, _ := lookup("TERM_PROGRAM")
	return set("KITTY_WINDOW_ID") || slices.Contains(graphicsTerminals, terminal) || program == "ghostty"
}
