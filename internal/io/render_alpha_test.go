package io

import (
	"bytes"
	"strings"
	"testing"

	"cp-atten/internal/rule"
)

func TestRenderReportContainsAlpha(t *testing.T) {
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
	if !strings.Contains(buf.String(), "0.001") {
		t.Errorf("report lacks derived alpha:\n%s", buf.String())
	}
}
