package security

import (
	"context"

	corev1 "k8s.io/api/core/v1"

	"github.com/kubelens/kubelens/internal/model"
)

type privilegedCheck struct{}

func (c *privilegedCheck) ID() string               { return "security.privileged" }
func (c *privilegedCheck) Name() string             { return "Privileged mode disabled" }
func (c *privilegedCheck) Category() model.Category { return model.CategorySecurity }
func (c *privilegedCheck) Evaluate(_ context.Context, pod *corev1.Pod) model.CheckResult {
	var privileged []string
	for _, ctr := range pod.Spec.Containers {
		if ctr.SecurityContext != nil && ctr.SecurityContext.Privileged != nil && *ctr.SecurityContext.Privileged {
			privileged = append(privileged, ctr.Name)
		}
	}
	for _, ctr := range pod.Spec.InitContainers {
		if ctr.SecurityContext != nil && ctr.SecurityContext.Privileged != nil && *ctr.SecurityContext.Privileged {
			privileged = append(privileged, ctr.Name)
		}
	}
	if len(privileged) == 0 {
		return pass(c, "No privileged containers detected.", nil)
	}
	return fail(c,
		"Privileged container detected.",
		"Do not run containers in privileged mode unless absolutely required.",
		map[string]any{"containers": privileged},
	)
}
