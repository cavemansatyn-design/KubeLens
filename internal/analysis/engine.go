package analysis

import (
	"context"
	"fmt"
	"time"

	corev1 "k8s.io/api/core/v1"

	"github.com/kubelens/kubelens/internal/cel"
	"github.com/kubelens/kubelens/internal/checks"
	"github.com/kubelens/kubelens/internal/health"
	"github.com/kubelens/kubelens/internal/model"
	"github.com/kubelens/kubelens/internal/policy"
	"github.com/kubelens/kubelens/internal/security"
)

// Options configures analysis execution.
type Options struct {
	PolicyFiles []string
	Policies    []*policy.Policy
	Strict      bool
}

// Engine runs health, security, and policy checks against a Pod.
type Engine struct {
	healthChecks   []checks.Check
	securityChecks []checks.Check
	evaluator      *cel.Evaluator
}

// NewEngine constructs an analysis engine with built-in checks.
func NewEngine() *Engine {
	return &Engine{
		healthChecks:   health.AllChecks(),
		securityChecks: security.AllChecks(),
		evaluator:      cel.NewEvaluator(),
	}
}

// Analyze runs all configured checks and returns a structured report.
func (e *Engine) Analyze(ctx context.Context, pod *corev1.Pod, opts Options) (*model.AnalysisReport, error) {
	if pod == nil {
		return nil, fmt.Errorf("pod is nil")
	}

	name := pod.Name
	if name == "" {
		name = "(unnamed)"
	}
	ns := pod.Namespace
	if ns == "" {
		ns = "default"
	}

	var results []model.CheckResult
	for _, c := range e.healthChecks {
		results = append(results, c.Evaluate(ctx, pod))
	}
	for _, c := range e.securityChecks {
		results = append(results, c.Evaluate(ctx, pod))
	}

	if len(opts.PolicyFiles) > 0 || len(opts.Policies) > 0 {
		policyResults, err := e.evaluateAllPolicies(ctx, pod, opts)
		if err != nil {
			return nil, err
		}
		results = append(results, policyResults...)
	}

	report := &model.AnalysisReport{
		SchemaVersion: model.SchemaVersion,
		ToolVersion:   model.ToolVersion,
		Resource: model.ResourceInfo{
			Kind:       "Pod",
			Name:       name,
			Namespace:  ns,
			Containers: len(pod.Spec.Containers),
		},
		Summary:     model.ComputeSummary(results),
		Checks:      results,
		GeneratedAt: time.Now().UTC(),
	}
	return report, nil
}

func (e *Engine) evaluateAllPolicies(ctx context.Context, pod *corev1.Pod, opts Options) ([]model.CheckResult, error) {
	var all []model.CheckResult
	for _, file := range opts.PolicyFiles {
		pol, err := policy.Load(file)
		if err != nil {
			return nil, fmt.Errorf("load policy %q: %w", file, err)
		}
		results, err := e.evaluator.EvaluatePolicyForPod(ctx, pod, pol)
		if err != nil {
			return nil, fmt.Errorf("evaluate policy %q: %w", pol.Metadata.Name, err)
		}
		all = append(all, results...)
	}
	for _, pol := range opts.Policies {
		if pol == nil {
			continue
		}
		results, err := e.evaluator.EvaluatePolicyForPod(ctx, pod, pol)
		if err != nil {
			return nil, fmt.Errorf("evaluate policy %q: %w", pol.Metadata.Name, err)
		}
		all = append(all, results...)
	}
	return all, nil
}
