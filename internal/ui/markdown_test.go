package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestRenderMarkdownGivesNoLinesForABlankBody(t *testing.T) {
	if lines := RenderMarkdown("  \n", 80); len(lines) != 0 {
		t.Fatalf("lines = %q", lines)
	}
}

func TestRenderMarkdownRendersTheBodyText(t *testing.T) {
	rendered := ansi.Strip(strings.Join(RenderMarkdown("# Heading\n\nSome words", 80), "\n"))

	if !strings.Contains(rendered, "Heading") || !strings.Contains(rendered, "Some words") {
		t.Fatalf("rendered = %q", rendered)
	}
}

func TestRenderMarkdownRemovesEscapeCharacters(t *testing.T) {
	rendered := strings.Join(RenderMarkdown("plain \x1b[31mred", 80), "\n")

	if strings.Contains(rendered, "\x1b[31m") {
		t.Fatalf("rendered = %q", rendered)
	}
}

func TestRenderMarkdownShowsTheAltTextAndAddressOfAnImageTag(t *testing.T) {
	const address = "https://github.com/user-attachments/assets/0b0d1f3c"
	for name, body := range map[string]string{
		"alone":        "Before\n\n<img width=\"300\" alt=\"the dialog\" src=\"" + address + "\">\n",
		"in a block":   "<p align=\"center\"><img alt=\"the dialog\" src=\"" + address + "\"></p>\n",
		"in a table":   "| a | b |\n| - | - |\n| <img alt=\"the dialog\" src=\"" + address + "\"> | x |\n",
		"without alt":  "<img src=\"" + address + "\">",
		"self-closing": "<IMG SRC=\"" + address + "\" alt=\"the dialog\" />",
	} {
		rendered := ansi.Strip(strings.Join(RenderMarkdown(body, 120), "\n"))

		if !strings.Contains(rendered, address) {
			t.Errorf("%s: the address is missing:\n%s", name, rendered)
		}
		expectedAlt := "the dialog"
		if name == "without alt" {
			expectedAlt = "image"
		}
		if !strings.Contains(rendered, expectedAlt) {
			t.Errorf("%s: the alt text %q is missing:\n%s", name, expectedAlt, rendered)
		}
	}
}

func TestRenderMarkdownLeavesAnImageTagInsideCodeAsWritten(t *testing.T) {
	const tag = `<img src="figure.png" alt="figure">`
	for name, body := range map[string]string{
		"fenced":   "```html\n" + tag + "\n```\n",
		"indented": "Text\n\n    " + tag + "\n",
		"span":     "Use `" + tag + "` for pictures.\n",
	} {
		rendered := ansi.Strip(strings.Join(RenderMarkdown(body, 120), "\n"))

		if !strings.Contains(rendered, tag) {
			t.Errorf("%s: the tag was rewritten:\n%s", name, rendered)
		}
	}
}

func TestMarkdownImagesReportsTableRowsAndTheWidthAttribute(t *testing.T) {
	body := "![plain](a.png \"title\")\n\n  | <img src=\"b.png\" width=\"250px\" alt=\"wide\"> |\n"

	images := MarkdownImages(body)

	if len(images) != 2 {
		t.Fatalf("images = %+v", images)
	}
	if images[0].Address != "a.png" || images[0].Alt != "plain" || images[0].InTable {
		t.Fatalf("first image = %+v", images[0])
	}
	if images[1].Address != "b.png" || images[1].Width != 250 || !images[1].InTable {
		t.Fatalf("second image = %+v", images[1])
	}
}
