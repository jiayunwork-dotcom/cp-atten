package io

import (
	"bytes"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"cp-atten/internal/rule"
)

// examplePath resolves the repository example directory relative to this
// package (internal/io).
func examplePath(name string) string {
	return filepath.Join("..", "..", "example", name)
}

// TestLoadsCoatedExample loads the pinned coated-km example and checks
// that the derived attenuation constant and protection length come out as
// expected for a good coating.
func TestLoadsCoatedExample(t *testing.T) {
	doc, err := LoadFile(examplePath("coated-km.json"))
	if err != nil {
		t.Fatalf("LoadFile() = %v", err)
	}
	doc, err = ApplyDefaults(doc)
	if err != nil {
		t.Fatalf("ApplyDefaults() = %v", err)
	}
	if err := doc.Validate(); err != nil {
		t.Fatalf("Validate() = %v", err)
	}
	s, err := doc.Solution()
	if err != nil {
		t.Fatalf("Solution() = %v", err)
	}
	if math.Abs(s.Alpha-1e-3) > 1e-9 {
		t.Errorf("alpha = %g, want 1e-3", s.Alpha)
	}
	v, err := rule.Summarize(s, doc.CriterionSpec())
	if err != nil {
		t.Fatalf("Summarize() = %v", err)
	}
	if v.Protect.None {
		t.Error("coated example reports no protection reach, want a positive reach")
	}
	if v.Protect.Length <= 0 {
		t.Errorf("protection length = %g, want positive", v.Protect.Length)
	}
	if v.Protect.Length >= doc.Length {
		t.Errorf("protection length = %g, want below pipe length %g", v.Protect.Length, doc.Length)
	}
}

// TestRejectsMalformedJSON checks that broken JSON surfaces as an error
// instead of silently producing zero values.
func TestRejectsMalformedJSON(t *testing.T) {
	inputs := []struct {
		name string
		data string
	}{
		{"empty", ""},
		{"not an object", "12345"},
		{"truncated", `{"resistance": 5e-4`},
		{"bad number", `{"resistance": abc}`},
	}
	for _, tc := range inputs {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := Parse([]byte(tc.data)); err == nil {
				t.Errorf("Parse(%q) = nil error, want error", tc.name)
			}
		})
	}
}

// TestDefaultsApplied checks that omitted optional fields are filled with
// the pinned defaults: insulated boundary, -0.55/-0.85/-1.20 V and 21
// samples.
func TestDefaultsApplied(t *testing.T) {
	doc, err := Parse([]byte(`{"resistance": 1e-4, "conductance": 1e-3, "current": 0.5, "length": 2000}`))
	if err != nil {
		t.Fatalf("Parse() = %v", err)
	}
	doc, err = ApplyDefaults(doc)
	if err != nil {
		t.Fatalf("ApplyDefaults() = %v", err)
	}
	if doc.Boundary != "insulated" {
		t.Errorf("boundary = %q, want %q", doc.Boundary, "insulated")
	}
	if doc.Samples != DefaultSamples {
		t.Errorf("samples = %d, want %d", doc.Samples, DefaultSamples)
	}
	c := doc.CriterionSpec()
	if c.Natural != -0.55 || c.Protect != -0.85 || c.Over != -1.20 {
		t.Errorf("criterion = %+v, want natural -0.55 / protect -0.85 / over -1.20", c)
	}
	if err := doc.Validate(); err != nil {
		t.Errorf("Validate() after defaults = %v, want nil", err)
	}
}

// TestReportContainsProtectionLength renders a full report and checks that
// the protection conclusion (length or full-coverage text) is present and
// derived from the solution rather than hard-coded.
func TestReportContainsProtectionLength(t *testing.T) {
	doc, err := LoadFile(examplePath("coated-km.json"))
	if err != nil {
		t.Fatalf("LoadFile() = %v", err)
	}
	doc, err = ApplyDefaults(doc)
	if err != nil {
		t.Fatalf("ApplyDefaults() = %v", err)
	}
	s, err := doc.Solution()
	if err != nil {
		t.Fatalf("Solution() = %v", err)
	}
	v, err := rule.Summarize(s, doc.CriterionSpec())
	if err != nil {
		t.Fatalf("Summarize() = %v", err)
	}
	var buf bytes.Buffer
	if err := RenderReport(doc, s, v, &buf); err != nil {
		t.Fatalf("RenderReport() = %v", err)
	}
	text := buf.String()
	if !strings.Contains(text, "保护长度") && !strings.Contains(text, "全长") {
		t.Errorf("report lacks protection length conclusion:\n%s", text)
	}
	if !strings.Contains(text, "0.001") {
		t.Errorf("report lacks derived alpha value:\n%s", text)
	}
}

// TestRejectsPhysicallyInvalidDocument checks top-level validation: a
// document with non-positive resistance or malformed boundary fails
// Validate even if JSON parses.
func TestRejectsPhysicallyInvalidDocument(t *testing.T) {
	inputs := []struct {
		name string
		data string
	}{
		{"zero resistance", `{"resistance": 0, "conductance": 1e-3, "current": 1, "length": 100}`},
		{"negative conductance", `{"resistance": 1e-4, "conductance": -1e-3, "current": 1, "length": 100}`},
		{"zero length", `{"resistance": 1e-4, "conductance": 1e-3, "current": 1, "length": 0}`},
		{"bad boundary", `{"resistance": 1e-4, "conductance": 1e-3, "current": 1, "length": 100, "boundary": "sealed"}`},
	}
	for _, tc := range inputs {
		t.Run(tc.name, func(t *testing.T) {
			doc, err := Parse([]byte(tc.data))
			if err != nil {
				t.Fatalf("Parse() = %v", err)
			}
			doc, err = ApplyDefaults(doc)
			if err != nil {
				t.Fatalf("ApplyDefaults() = %v", err)
			}
			if err := doc.Validate(); err == nil {
				t.Errorf("Validate() = nil, want error for %s", tc.name)
			}
		})
	}
}

// TestStdinLoading checks the stdin path through LoadStdin.
func TestStdinLoading(t *testing.T) {
	data := `{"resistance": 1e-4, "conductance": 1e-3, "current": 0.5, "length": 2000}`
	doc, err := LoadStdin(strings.NewReader(data))
	if err != nil {
		t.Fatalf("LoadStdin() = %v", err)
	}
	doc, err = ApplyDefaults(doc)
	if err != nil {
		t.Fatalf("ApplyDefaults() = %v", err)
	}
	if err := doc.Validate(); err != nil {
		t.Errorf("Validate() = %v, want nil", err)
	}
}

// TestMissingFileReportsError checks that a non-existent example path
// produces an error rather than a zero document.
func TestMissingFileReportsError(t *testing.T) {
	missing := filepath.Join(os.TempDir(), "cp-atten-no-such-file.json")
	if _, err := LoadFile(missing); err == nil {
		t.Error("LoadFile(missing) = nil error, want error")
	}
}
