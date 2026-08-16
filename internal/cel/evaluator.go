package cel

import (
	"context"
	"fmt"
	"time"

	"github.com/google/cel-go/cel"
	corev1 "k8s.io/api/core/v1"

	"github.com/kubelens/kubelens/internal/model"
	"github.com/kubelens/kubelens/internal/policy"
)

// Evaluator compiles and evaluates CEL policy checks.
type Evaluator struct {
	env *cel.Env
}

// NewEvaluator constructs a reusable CEL environment.
func NewEvaluator() *Evaluator {
	env, err := cel.NewEnv(
		cel.Variable("object", cel.DynType),
	)
	if err != nil {
		panic(fmt.Sprintf("create cel env: %v", err))
	}
	return &Evaluator{env: env}
}

// Compile validates a CEL expression.
func (e *Evaluator) Compile(expression string) (cel.Program, error) {
	ast, issues := e.env.Compile(expression)
	if issues != nil && issues.Err() != nil {
		return nil, fmt.Errorf("compile: %s", issues.Err())
	}
	prg, err := e.env.Program(ast)
	if err != nil {
		return nil, fmt.Errorf("program: %w", err)
	}
	return prg, nil
}

// EvaluatePolicyForPod evaluates all checks in a policy against a Pod.
func (e *Evaluator) EvaluatePolicyForPod(ctx context.Context, pod *corev1.Pod, pol *policy.Policy) ([]model.CheckResult, error) {
	podObject, err := PodObject(pod)
	if err != nil {
		return nil, err
	}
	return e.EvaluatePolicy(ctx, podObject, pol)
}

// EvaluatePolicy runs all checks in a policy against the given CEL object map.
func (e *Evaluator) EvaluatePolicy(ctx context.Context, podObject map[string]any, pol *policy.Policy) ([]model.CheckResult, error) {
	var results []model.CheckResult
	for _, check := range pol.Spec.Checks {
		results = append(results, e.evaluateCheck(ctx, podObject, pol, check))
	}
	return results, nil
}

func (e *Evaluator) evaluateCheck(ctx context.Context, podObject map[string]any, pol *policy.Policy, check policy.Check) model.CheckResult {
	start := time.Now()
	id := fmt.Sprintf("policy.%s", check.Name)

	prg, err := e.Compile(check.Expression)
	if err != nil {
		return model.CheckResult{
			ID:       id,
			Category: model.CategoryPolicy,
			Name:     check.Name,
			Status:   model.StatusError,
			Message:  fmt.Sprintf("failed to compile policy %q: %v", check.Name, err),
			Trace: &model.DecisionTrace{
				PolicyID:   pol.Metadata.Name,
				PolicyName: check.Name,
				Expression: check.Expression,
				Category:   string(model.CategoryPolicy),
				Phase:      "compile",
				Error:      err.Error(),
				Decision:   "ERROR",
				Duration:   time.Since(start).String(),
			},
		}
	}

	out, _, err := prg.Eval(podObject)
	duration := time.Since(start)
	if err != nil {
		return model.CheckResult{
			ID:       id,
			Category: model.CategoryPolicy,
			Name:     check.Name,
			Status:   model.StatusError,
			Message:  fmt.Sprintf("failed to evaluate policy %q: %v", check.Name, err),
			Trace: &model.DecisionTrace{
				PolicyID:   pol.Metadata.Name,
				PolicyName: check.Name,
				Expression: check.Expression,
				Category:   string(model.CategoryPolicy),
				Phase:      "evaluate",
				Error:      err.Error(),
				Decision:   "ERROR",
				Duration:   duration.String(),
			},
		}
	}

	val, ok := out.Value().(bool)
	if !ok {
		return model.CheckResult{
			ID:       id,
			Category: model.CategoryPolicy,
			Name:     check.Name,
			Status:   model.StatusError,
			Message:  fmt.Sprintf("policy %q expression must return bool, got %T", check.Name, out.Value()),
			Trace: &model.DecisionTrace{
				PolicyID:   pol.Metadata.Name,
				PolicyName: check.Name,
				Expression: check.Expression,
				Category:   string(model.CategoryPolicy),
				Phase:      "evaluate",
				Result:     out.Value(),
				Error:      "expression did not return bool",
				Decision:   "ERROR",
				Duration:   duration.String(),
			},
		}
	}

	observed := extractObserved(podObject, check.Expression)
	evaluation := formatEvaluation(check.Expression, observed, val)
	trace := &model.DecisionTrace{
		PolicyID:   pol.Metadata.Name,
		PolicyName: check.Name,
		Expression: check.Expression,
		Category:   string(model.CategoryPolicy),
		Phase:      "evaluate",
		Observed:   observed,
		Evaluation: evaluation,
		Result:     val,
		Duration:   duration.String(),
	}

	msg := check.Message
	if msg == "" {
		msg = check.Description
	}
	if msg == "" {
		msg = check.Name
	}

	if val {
		trace.Decision = "PASS"
		return model.CheckResult{
			ID: id, Category: model.CategoryPolicy, Name: check.Name,
			Status: model.StatusPass, Message: msg, Trace: trace,
		}
	}

	trace.Decision = "FAIL"
	status := model.StatusFail
	if check.Severity == policy.SeverityWarning {
		status = model.StatusWarn
		trace.Decision = "WARN"
	}
	return model.CheckResult{
		ID: id, Category: model.CategoryPolicy, Name: check.Name,
		Status: status, Message: msg, Trace: trace,
		Recommendation: check.Description,
	}
}
