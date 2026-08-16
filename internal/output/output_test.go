package output_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/kubelens/kubelens/internal/model"
	"github.com/kubelens/kubelens/internal/output"
)

func TestJSONOutput(t *testing.T) {
	report := &model.AnalysisReport{
		SchemaVersion: model.SchemaVersion,
		ToolVersion:   model.ToolVersion,
		Resource:      model.ResourceInfo{Kind: "Pod", Name: "demo", Namespace: "default", Containers: 1},
		Summary:       model.Summary{Total: 1, Passed: 1},
		Checks: []model.CheckResult{{
			ID: "health.image-specified", Category: model.CategoryHealth,
			Name: "Image specified", Status: model.StatusPass,
		}},
		GeneratedAt: time.Now().UTC(),
	}
	var buf bytes.Buffer
	if err := output.Render(&buf, report, output.FormatJSON, false, false); err != nil {
		t.Fatal(err)
	}
	var decoded model.AnalysisReport
	if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if decoded.Resource.Name != "demo" {
		t.Fatalf("name = %q", decoded.Resource.Name)
	}
}

func TestTerminalOutputContainsSections(t *testing.T) {
	report := &model.AnalysisReport{
		Resource: model.ResourceInfo{Kind: "Pod", Name: "demo", Namespace: "default", Containers: 1},
		Summary:  model.Summary{Total: 1, Passed: 1},
		Checks: []model.CheckResult{{
			ID: "security.privileged", Category: model.CategorySecurity,
			Name: "Privileged mode disabled", Status: model.StatusPass,
		}},
	}
	var buf bytes.Buffer
	if err := output.Render(&buf, report, output.FormatTerminal, false, false); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, want := range []string{"KubeLens", "SECURITY", "SUMMARY"} {
		if !strings.Contains(out, want) {
			t.Fatalf("output missing %q", want)
		}
	}
}

func TestExitCode(t *testing.T) {
	report := &model.AnalysisReport{
		Summary: model.Summary{Failed: 1},
	}
	if got := output.ExitCode(report, false); got != output.ExitFail {
		t.Fatalf("exit = %d", got)
	}
}
