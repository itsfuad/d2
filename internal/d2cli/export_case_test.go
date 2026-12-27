package d2cli

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExportExtensionCase(t *testing.T) {
	for _, ext := range SUPPORTED_EXTENSIONS {
		t.Run(string(ext), func(t *testing.T) {
			for _, suffix := range []string{string(ext), strings.ToUpper(string(ext)), strings.ToUpper(string(ext)[:2]) + string(ext)[2:]} {
				if got := getExportExtension("Project.v2/Diagram" + suffix); got != ext {
					t.Errorf("extension %q selected %q, want %q", suffix, got, ext)
				}
			}
		})
	}

	t.Run("named PNG", func(t *testing.T) {
		dir := t.TempDir()
		const name = "Diagram.PnG"
		if _, err := imageCLI(t, dir, "a -> b", name); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := png.DecodeConfig(bytes.NewReader(data)); err != nil {
			t.Fatalf("expected PNG, got %q: %v", data[:min(12, len(data))], err)
		}
	})

	t.Run("explicit format wins", func(t *testing.T) {
		format := "jSoN"
		if got, err := getOutputFormat(&format, "Diagram.PNG"); err != nil || got != JSON {
			t.Fatalf("format override returned %q, %v", got, err)
		}
	})

	t.Run("legacy PowerPoint", func(t *testing.T) {
		for _, name := range []string{"diagram.ppt", "diagram.PPT", "diagram.PpT"} {
			if _, err := imageCLI(t, t.TempDir(), "a", name); err == nil || !strings.Contains(err.Error(), "pptx") {
				t.Errorf("%s should recommend pptx, got %v", name, err)
			}
		}
	})
}

func TestFontExtensionCase(t *testing.T) {
	dir := t.TempDir()
	font, err := os.ReadFile(filepath.Join("..", "..", "d2renderers", "d2fonts", "ttf", "SourceSansPro-Regular.ttf"))
	if err != nil {
		t.Fatal(err)
	}
	for _, ext := range []string{".ttf", ".TTF", ".TtF", ".otf"} {
		path := filepath.Join(dir, "font"+ext)
		if err := os.WriteFile(path, font, 0600); err != nil {
			t.Fatal(err)
		}
		_, err := imageCLI(t, dir, "a", "--font-regular", path, "out.svg")
		if ext == ".otf" {
			if err == nil || !strings.Contains(err.Error(), "expected .ttf") {
				t.Errorf("unsupported extension %s: %v", ext, err)
			}
		} else if err != nil {
			t.Errorf("font extension %s: %v", ext, err)
		}
	}
}
