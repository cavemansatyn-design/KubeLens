package model_test

import (
	"testing"

	"github.com/kubelens/kubelens/internal/model"
)

func TestComputeSummary(t *testing.T) {
	checks := []model.CheckResult{
		{Status: model.StatusPass},
		{Status: model.StatusPass},
		{Status: model.StatusWarn},
		{Status: model.StatusFail},
		{Status: model.StatusError},
		{Status: model.StatusSkip},
	}
	s := model.ComputeSummary(checks)
	if s.Total != 6 || s.Passed != 2 || s.Warnings != 1 || s.Failed != 1 || s.Errors != 1 || s.Skipped != 1 {
		t.Fatalf("unexpected summary: %+v", s)
	}
	if !s.HasFailures() {
		t.Fatal("expected failures")
	}
}
