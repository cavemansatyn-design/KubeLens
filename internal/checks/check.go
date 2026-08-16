package checks

import (
	"context"

	corev1 "k8s.io/api/core/v1"

	"github.com/kubelens/kubelens/internal/model"
)

// Check evaluates a Pod and returns a structured result.
type Check interface {
	ID() string
	Name() string
	Category() model.Category
	Evaluate(ctx context.Context, pod *corev1.Pod) model.CheckResult
}
