package github

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/ghmeier/operator/internal/shell"
)

const attachmentPrefix = "https://github.com/user-attachments/assets/"

var repositoryAssetPattern = regexp.MustCompile(`^https://github\.com/[^/]+/[^/]+/assets/`)

func (github *provider) Image(address string) ([]byte, error) {
	if !strings.HasPrefix(address, attachmentPrefix) && !repositoryAssetPattern.MatchString(address) {
		return nil, fmt.Errorf("%s is not a GitHub attachment, so it is not fetched", address)
	}
	return shell.Run("gh", "api", address)
}
