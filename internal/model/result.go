package model

import "time"

const (
	SchemaVersion = "1"
	ToolVersion   = "0.1.0"
)

// Status represents the outcome of a single check.
type Status string

const (
	StatusPass  Status = "pass"
	StatusFail  Status = "fail"
	StatusWarn  Status = "warn"
	StatusError Status = "error"
	StatusSkip  Status = "skip"
)

// Category groups related checks.
type Category string

const (
	CategoryHealth   Category = "health"
	CategorySecurity Category = "security"
	CategoryPolicy   Category = "policy"
)

// DecisionTrace captures structured CEL evaluation details.
type DecisionTrace struct {
	PolicyID   string         `json:"policyId,omitempty"`
	PolicyName string         `json:"policyName,omitempty"`
	Expression string         `json:"expression,omitempty"`
	Category   string         `json:"category,omitempty"`
	Phase      string         `json:"phase,omitempty"`
	Observed   map[string]any `json:"observed,omitempty"`
	Evaluation string         `json:"evaluation,omitempty"`
	Result     any            `json:"result,omitempty"`
	Decision   string         `json:"decision,omitempty"`
	Error      string         `json:"error,omitempty"`
	Duration   string         `json:"duration,omitempty"`
}

// CheckResult is a single analysis finding.
type CheckResult struct {
	ID             string         `json:"id"`
	Category       Category       `json:"category"`
	Name           string         `json:"name"`
	Status         Status         `json:"status"`
	Message        string         `json:"message,omitempty"`
	Observed       map[string]any `json:"observed,omitempty"`
	Recommendation string         `json:"recommendation,omitempty"`
	Trace          *DecisionTrace `json:"trace,omitempty"`
}

// ResourceInfo identifies the analyzed Pod.
type ResourceInfo struct {
	Kind       string `json:"kind"`
	Name       string `json:"name"`
	Namespace  string `json:"namespace"`
	Containers int    `json:"containers,omitempty"`
}

// Summary aggregates check counts.
type Summary struct {
	Total    int `json:"total"`
	Passed   int `json:"passed"`
	Warnings int `json:"warnings"`
	Failed   int `json:"failed"`
	Errors   int `json:"errors"`
	Skipped  int `json:"skipped"`
}

// AnalysisReport is the top-level analysis output.
type AnalysisReport struct {
	SchemaVersion string        `json:"schemaVersion"`
	ToolVersion   string        `json:"toolVersion"`
	Resource      ResourceInfo  `json:"resource"`
	Summary       Summary       `json:"summary"`
	Checks        []CheckResult `json:"checks"`
	GeneratedAt   time.Time     `json:"generatedAt"`
}

// ComputeSummary derives summary statistics from check results.
func ComputeSummary(checks []CheckResult) Summary {
	var s Summary
	s.Total = len(checks)
	for _, c := range checks {
		switch c.Status {
		case StatusPass:
			s.Passed++
		case StatusWarn:
			s.Warnings++
		case StatusFail:
			s.Failed++
		case StatusError:
			s.Errors++
		case StatusSkip:
			s.Skipped++
		}
	}
	return s
}

// HasFailures returns true when any check failed or errored.
func (s Summary) HasFailures() bool {
	return s.Failed > 0 || s.Errors > 0
}

// HasWarnings returns true when any check produced a warning.
func (s Summary) HasWarnings() bool {
	return s.Warnings > 0
}
