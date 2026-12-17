package github

import (
	"reflect"
	"testing"
)

func TestImageFetchesGitHubAttachmentsThroughTheGhLogin(t *testing.T) {
	for _, address := range []string{
		"https://github.com/user-attachments/assets/0b0d1f3c-5d1e-4a53-8c47-3f0a6c1d9e11",
		"https://github.com/acme/storefront/assets/12345/0b0d1f3c-5d1e-4a53-8c47-3f0a6c1d9e11",
	} {
		stub := stubShell(t, "png bytes")

		image, err := providerFor(storefront).Image(address)

		if err != nil || !reflect.DeepEqual(image, []byte("png bytes")) {
			t.Fatalf("image = %q, error = %v", image, err)
		}
		stub.assertCommands(t, []string{"gh", "api", address})
	}
}

func TestImageRunsNoCommandForAnAddressOutsideGitHubAttachments(t *testing.T) {
	stub := stubShell(t, "png bytes")

	_, err := providerFor(storefront).Image("https://tracker.example.com/pixel.png")

	if err == nil {
		t.Fatal("expected an error")
	}
	stub.assertCommands(t)
}
