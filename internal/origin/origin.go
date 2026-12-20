// Package origin tells which GitHub repository a local checkout comes from.
package origin

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/ghmeier/operator/internal/shell"
)

var remoteAddress = regexp.MustCompile(`^(?:git@github\.com:|ssh://git@github\.com/|https://github\.com/)([^/]+)/([^/]+?)(?:\.git)?/?$`)

// Repository returns "owner/name".
func Repository(directory string) (string, error) {
	output, err := shell.RunIn(directory, "git", "remote", "get-url", "origin")
	if err != nil {
		return "", fmt.Errorf("cannot read the origin remote: %w", err)
	}
	remote := strings.TrimSpace(string(output))
	match := remoteAddress.FindStringSubmatch(remote)
	if match == nil {
		return "", fmt.Errorf("the origin remote %q is not a repository on github.com", remote)
	}
	return match[1] + "/" + match[2], nil
}
