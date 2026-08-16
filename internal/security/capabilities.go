package security

import (
	"context"

	corev1 "k8s.io/api/core/v1"

	"github.com/kubelens/kubelens/internal/model"
)

var dangerousCapabilities = map[string]struct{}{
	"SYS_ADMIN":     {},
	"NET_ADMIN":     {},
	"SYS_PTRACE":    {},
	"DAC_OVERRIDE":  {},
}

type capabilitiesCheck struct{}

func (c *capabilitiesCheck) ID() string               { return "security.capabilities" }
func (c *capabilitiesCheck) Name() string             { return "Linux capabilities restricted" }
func (c *capabilitiesCheck) Category() model.Category { return model.CategorySecurity }
func (c *capabilitiesCheck) Evaluate(_ context.Context, pod *corev1.Pod) model.CheckResult {
	var findings []map[string]any
	for _, ctr := range pod.Spec.Containers {
		if ctr.SecurityContext == nil || ctr.SecurityContext.Capabilities == nil {
			continue
		}
		for _, cap := range ctr.SecurityContext.Capabilities.Add {
			if _, ok := dangerousCapabilities[string(cap)]; ok {
				findings = append(findings, map[string]any{
					"container":  ctr.Name,
					"capability": string(cap),
				})
			}
		}
	}
	if len(findings) == 0 {
		return pass(c, "No dangerous added capabilities detected.", nil)
	}
	return fail(c,
		"Dangerous Linux capabilities are added to one or more containers.",
		"Drop unnecessary capabilities and avoid adding privileged capabilities.",
		map[string]any{"capabilities": findings},
	)
}
