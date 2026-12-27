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

func TestASCIIExportMode(t *testing.T) {
	const input = "a -> b"
	for _, tc := range []struct {
		name              string
		env               []string
		flags             []string
		standard, invalid bool
	}{
		{"standard", nil, []string{"--ascii-mode=standard"}, true, false},
		{"mixed", nil, []string{"--ascii-mode=StAnDaRd"}, true, false},
		{"env", []string{"D2_ASCII_MODE=STANDARD"}, nil, true, false},
		{"flag overrides env", []string{"D2_ASCII_MODE=extended"}, []string{"--ascii-mode=STANDARD"}, true, false},
		{"default", nil, nil, false, false},
		{"extended", nil, []string{"--ascii-mode=EXTENDED"}, false, false},
		{"typo", nil, []string{"--ascii-mode=typo"}, false, true},
		{"empty", nil, []string{"--ascii-mode="}, false, true},
		{"bad env", []string{"D2_ASCII_MODE=typo"}, nil, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := append(tc.flags, "--stdout-format=ascii", "-")
			data, err := imageCLIWithEnv(t, t.TempDir(), input, tc.env, args...)
			if tc.invalid {
				if err == nil || !strings.Contains(err.Error(), "ascii-mode") || len(data) != 0 {
					t.Fatalf("expected a usage error with no output, got %v and %d bytes", err, len(data))
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if tc.standard {
				if !bytes.Contains(data, []byte("+")) || bytes.IndexFunc(data, func(r rune) bool { return r > 127 }) >= 0 {
					t.Fatalf("expected plain ASCII, got %q", data)
				}
			} else if !bytes.Contains(data, []byte("┌")) {
				t.Fatalf("expected Unicode, got %q", data)
			}
		})
	}
	t.Run("unrelated output", func(t *testing.T) {
		data, err := imageCLIWithEnv(t, t.TempDir(), input, []string{"D2_ASCII_MODE=typo"}, "--stdout-format=svg", "-")
		if err != nil || !bytes.Contains(data, []byte("<svg")) {
			t.Fatalf("text mode affected SVG export: %v", err)
		}
	})
}
