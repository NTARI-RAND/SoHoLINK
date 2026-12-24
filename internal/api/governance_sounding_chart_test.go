package api

import (
	"bytes"
	"fmt"
	"html/template"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func polylines(s svgSeries) []string { return s.Segments }

// A missing sample must leave a visible gap: the chart may not draw a line
// across a day the table reports as missing.
func TestBuildLineChartBreaksLinesAtMissingSamples(t *testing.T) {
	f := func(v float64) *float64 { return &v }
	labels := []string{"d1", "d2", "d3", "d4"}
	values := []*float64{f(2), nil, f(4), f(3)}
	vm := buildLineChart(labels, [][]*float64{values}, []svgLegend{{Hue: "red", Label: "vCPU"}})

	if len(vm.Series) != 1 {
		t.Fatalf("series = %d, want 1", len(vm.Series))
	}
	s := vm.Series[0]
	if len(s.Dots) != 3 {
		t.Fatalf("dots = %d, want one per measured sample (3)", len(s.Dots))
	}
	pt := func(d svgDot) string { return fmt.Sprintf("%g,%g", d.X, d.Y) }
	want := []string{pt(s.Dots[1]) + " " + pt(s.Dots[2])}
	if got := polylines(s); !reflect.DeepEqual(got, want) {
		t.Fatalf("polylines = %q, want only the segment between the final two samples %q", got, want)
	}
	// The isolated first sample stays visible as a dot at its own value.
	if s.Dots[0].X >= s.Dots[1].X || s.Dots[0].Y <= s.Dots[1].Y {
		t.Fatalf("first dot %v should sit left of and below the d3 dot %v", s.Dots[0], s.Dots[1])
	}
	// The input values are not changed by drawing.
	if *values[0] != 2 || values[1] != nil || *values[2] != 4 || *values[3] != 3 {
		t.Fatalf("input values changed: %v", values)
	}
}

func TestBuildLineChartKeepsUnbrokenSeriesAsOneLine(t *testing.T) {
	f := func(v float64) *float64 { return &v }
	vm := buildLineChart([]string{"a", "b", "c"}, [][]*float64{{f(1), f(2), f(3)}}, []svgLegend{{Hue: "red", Label: "vCPU"}})
	if got := polylines(vm.Series[0]); len(got) != 1 || len(vm.Series[0].Dots) != 3 {
		t.Fatalf("polylines = %q dots = %d, want one line through 3 points", got, len(vm.Series[0].Dots))
	}
}

// The page template must render a gappy series: one polyline per segment and a
// dot for every measured sample, including the isolated one.
func TestSoundingLineChartTemplateRendersGaps(t *testing.T) {
	f := func(v float64) *float64 { return &v }
	vm := buildLineChart([]string{"d1", "d2", "d3", "d4"}, [][]*float64{{f(2), nil, f(4), f(3)}}, []svgLegend{{Hue: "red", Label: "vCPU"}})
	tmpl, err := template.ParseFiles(filepath.Join("..", "..", "web", "templates", "gov_sounding.html"))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	var out bytes.Buffer
	if err := tmpl.ExecuteTemplate(&out, "lineChart", vm); err != nil {
		t.Fatalf("render lineChart: %v", err)
	}
	html := out.String()
	if n := strings.Count(html, "<polyline"); n != 1 {
		t.Fatalf("polylines = %d, want 1:\n%s", n, html)
	}
	if !strings.Contains(html, `points="`+vm.Series[0].Segments[0]+`"`) {
		t.Fatalf("polyline does not use the final segment:\n%s", html)
	}
	if n := strings.Count(html, `<circle`); n != 3 || strings.Count(html, `fill="red"`) != 3 {
		t.Fatalf("want 3 red dots, got %d circles:\n%s", n, html)
	}
}
