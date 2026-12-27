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
