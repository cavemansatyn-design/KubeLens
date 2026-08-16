package analysis_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/kubelens/kubelens/internal/analysis"
	"github.com/kubelens/kubelens/internal/input"
	"github.com/kubelens/kubelens/internal/model"
)

func TestAnalyzeInsecurePod(t *testing.T) {
	path := filepath.Join("..", "..", "examples", "insecure-pod.yaml")
	pod, err := input.LoadPodFromFile(path)
	if err != nil {
		t.Fatal(err)
	}
	engine := analysis.NewEngine()
	report, err := engine.Analyze(context.Background(), pod, analysis.Options{
		PolicyFiles: []string{filepath.Join("..", "..", "examples", "policies", "basic.yaml")},
	})
	if err != nil {
		t.Fatal(err)
	}
	if report.Summary.Total == 0 {
		t.Fatal("expected checks")
	}
	if report.Summary.Failed == 0 {
		t.Fatal("expected at least one failure for insecure pod")
	}
	foundReadiness := false
	for _, c := range report.Checks {
		if c.ID == "health.readiness-probe" && c.Status == model.StatusFail {
			foundReadiness = true
		}
	}
	if !foundReadiness {
		t.Fatal("expected readiness probe failure")
	}
}

func TestAnalyzeSecurePod(t *testing.T) {
	path := filepath.Join("..", "..", "examples", "secure-pod.yaml")
	pod, err := input.LoadPodFromFile(path)
	if err != nil {
		t.Fatal(err)
	}
	engine := analysis.NewEngine()
	report, err := engine.Analyze(context.Background(), pod, analysis.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if report.Summary.Failed > 0 {
		t.Fatalf("expected no failures, got %d", report.Summary.Failed)
	}
}
