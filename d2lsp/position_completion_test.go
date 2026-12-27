package d2lsp

import (
	"slices"
	"strings"
	"testing"

	"github.com/d2lang/d2/d2ast"
)

func TestNearCompletionContexts(t *testing.T) {
	var edgePositions []string
	for _, pos := range d2ast.LabelPositionsArray {
		if d2ast.LabelPositionsMapping[pos].IsEdgePosition() {
			edgePositions = append(edgePositions, pos)
		}
	}
	for _, tc := range []struct {
		source     string
		positions  []string
		objectHint bool
	}{
		{"a.near: |", d2ast.NearConstantsArray, true},
		{"a: {near: |}", d2ast.NearConstantsArray, true},
		{"layers.one.a.near: |", d2ast.NearConstantsArray, true},
		{"classes.card.near: |", d2ast.NearConstantsArray, true},
		{"container.child.near: |", nil, true},
		{"container: {child: {near: |}}", nil, true},
		{"\"tooltip\".near: |", d2ast.NearConstantsArray, true},
		{"a.tooltip.near: |", d2ast.TooltipPositionsArray, false},
		{"a.ToOlTiP.NeAr: |", d2ast.TooltipPositionsArray, false},
		{"a: {tooltip.near: |}", d2ast.TooltipPositionsArray, false},
		{"a.tooltip: hello {near: |}", d2ast.TooltipPositionsArray, false},
		{"a: {tooltip: hello {near: |}}", d2ast.TooltipPositionsArray, false},
		{"(a -> b)[0].tooltip: hello {near: |}", d2ast.TooltipPositionsArray, false},
		{"a -> b: {tooltip.near: |}", d2ast.TooltipPositionsArray, false},
		{"a.label.near: |", d2ast.LabelPositionsArray, false},
		{"a: {label: hello {near: |}}", d2ast.LabelPositionsArray, false},
		{"a: {icon.near: |}", d2ast.LabelPositionsArray, false},
		{"a.icon: {near: |}", d2ast.LabelPositionsArray, false},
		{"a.annotation.near: |", d2ast.AnnotationPositionsArray, false},
		{"a: {annotation: note {near: |}}", d2ast.AnnotationPositionsArray, false},
		{"a -> b: {icon.near: |}", edgePositions, false},
		{"(a -> b)[0].icon: {near: |}", edgePositions, false},
		{"a -> b: {label.near: |}", d2ast.LabelPositionsArray, false},
		{"layout: sequence; a -> b: {label.near: |}", edgePositions, false},
		{"layout: sequence; (a -> b)[0].label.near: |", edgePositions, false},
		{"box: {layout: sequence; a -> b: {label: hi {near: |}}}", edgePositions, false},
		{"layout: sequence; scenarios.alt: {a -> b: {label.near: |}}", edgePositions, false},
		{"layout: sequence; layers.alt: {a -> b: {label.near: |}}", d2ast.LabelPositionsArray, false},
		{"layout: sequence; a.label.near: |", d2ast.LabelPositionsArray, false},
	} {
		t.Run(tc.source, func(t *testing.T) {
			before, after, _ := strings.Cut(tc.source, "|")
			items, err := GetCompletionItems(before+after, 0, len(before))
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			var hint bool
			for _, item := range items {
				if item.Label == "(object ID)" && item.InsertText == "" {
					hint = true
				} else {
					got = append(got, item.InsertText)
				}
			}
			if hint != tc.objectHint || !slices.Equal(got, tc.positions) {
				t.Errorf("got %d positions, object hint %t; want %d positions, object hint %t", len(got), hint, len(tc.positions), tc.objectHint)
			}
		})
	}
}

func TestTooltipNearProperty(t *testing.T) {
	for _, source := range []string{"a.tooltip.|", "a: {tooltip.|}", "(a -> b)[0].tooltip.|"} {
		before, after, _ := strings.Cut(source, "|")
		items, err := GetCompletionItems(before+after, 0, len(before))
		if err != nil || len(items) != 1 || items[0].InsertText != "near: " {
			t.Errorf("%s: expected near property, got %v, %v", source, items, err)
		}
	}
}
