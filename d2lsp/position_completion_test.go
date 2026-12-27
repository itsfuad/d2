package d2lsp

import (
	"strings"
	"testing"
	"unicode/utf16"
)

func TestCompletionLeadingBlankLine(t *testing.T) {
	for _, key := range []string{"a.style.", "😀.style.", "é.layout:", "a.icon."} {
		want, err := GetCompletionItems(key, 0, len(key))
		if err != nil || len(want) == 0 {
			t.Fatalf("no control suggestions for %q: %v", key, err)
		}
		for _, prefix := range []string{"\n", "\n\n", "\r\n", "# comment\n"} {
			text := prefix + key
			line := strings.Count(prefix, "\n")
			got, err := GetCompletionItems(text, line, len(key))
			if err != nil || !equalCompletionSets(got, want) {
				t.Errorf("UTF-8 %q got %d items, want %d: %v", text, len(got), len(want), err)
			}
			got, err = GetCompletionItemsUTF16(text, line, len(utf16.Encode([]rune(key))))
			if err != nil || !equalCompletionSets(got, want) {
				t.Errorf("UTF-16 %q got %d items, want %d: %v", text, len(got), len(want), err)
			}
		}
	}
}
