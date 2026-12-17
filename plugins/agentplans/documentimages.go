package agentplans

import (
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/ghmeier/operator/internal/ui"
)

func withLocalImageAddresses(body string, row Row) string {
	images := ui.MarkdownImages(body)
	for index := len(images) - 1; index >= 0; index-- {
		image := images[index]
		local, isLocal := localImagePath(image.Address, row)
		if !isLocal {
			continue
		}
		original := body[image.Start:image.End]
		found := strings.Index(original, image.Address)
		if found < 0 {
			continue
		}
		replacement := local
		if strings.HasPrefix(original, "!") && !strings.HasPrefix(original[found-1:], "<") && strings.ContainsAny(local, " ()") {
			replacement = "<" + local + ">"
		}
		body = body[:image.Start] + original[:found] + replacement + original[found+len(image.Address):] + body[image.End:]
	}
	return body
}

func localImagePath(address string, row Row) (string, bool) {
	if strings.Contains(address, "://") || strings.HasPrefix(address, "data:") {
		return "", false
	}
	if unescaped, err := url.PathUnescape(address); err == nil {
		address = unescaped
	}
	if strings.HasPrefix(address, "/") {
		return filepath.Join(row.Checkout, address), true
	}
	return filepath.Join(filepath.Dir(row.Path), address), true
}

func readLocalImage(address string) ([]byte, error) {
	if !filepath.IsAbs(address) {
		return nil, errors.New(address + " is not a file beside the document, so it stays a link")
	}
	return os.ReadFile(address)
}
