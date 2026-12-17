package agentplans

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ghmeier/operator/internal/plugin/plugintest"
	"github.com/ghmeier/operator/internal/ui"
)

func TestDocumentDrawsAnImageFoundBesideItAndKeepsARemoteOneAsALink(t *testing.T) {
	remote := "https://example.test/remote.png"
	example := framedDoc()
	example.body = "# Plan\n\n![sketch](figures/sketch.png)\n\n![remote](" + remote + ")\n"
	apl := installFakeApl(t, false)
	checkout := apl.newCheckout(t, "storefront", example)
	documentDirectory := filepath.Dir(filepath.Join(checkout, ".apl", example.file))
	if err := os.MkdirAll(filepath.Join(documentDirectory, "figures"), 0o755); err != nil {
		t.Fatal(err)
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, image.NewRGBA(image.Rect(0, 0, 60, 30))); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(documentDirectory, "figures", "sketch.png"), encoded.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	var terminal strings.Builder
	host := hostFor(t, checkout)
	if err := host.Images().Enable(&terminal, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	model := host.Model()
	plugintest.Resize(t, model, 160, 40)
	plugintest.Start(t, model)

	plugintest.Press(t, model, "enter")

	shown := model.View()
	if !strings.Contains(shown, string(ui.ImagePlaceholder)) || strings.Contains(shown, "sketch") {
		t.Fatalf("the local image was not drawn:\n%s", shown)
	}
	if !strings.Contains(shown, remote) {
		t.Fatalf("the remote image did not stay a link:\n%s", shown)
	}
}
