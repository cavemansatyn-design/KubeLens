package security

import (
	"context"
	"strings"

	corev1 "k8s.io/api/core/v1"

	"github.com/kubelens/kubelens/internal/checks"
	"github.com/kubelens/kubelens/internal/model"
)

// AllChecks returns built-in KubeLens security checks in stable order.
func AllChecks() []checks.Check {
	return []checks.Check{
		&privilegedCheck{},
		&hostNetworkCheck{},
		&hostPIDCheck{},
		&hostIPCCheck{},
		&runAsNonRootCheck{},
		&runAsUserCheck{},
		&capabilitiesCheck{},
		&seccompCheck{},
		&userNamespaceCheck{},
		&resourceLimitsCheck{},
	}
}

func userNamespaceEnabled(pod *corev1.Pod) bool {
	if pod.Spec.HostUsers == nil {
		return false
	}
	return !*pod.Spec.HostUsers
}

func pass(c checks.Check, msg string, observed map[string]any) model.CheckResult {
	return checks.PassWithObserved(c, msg, observed)
}

func warn(c checks.Check, msg, rec string, observed map[string]any) model.CheckResult {
	return checks.Warn(c, msg, rec, observed)
}

func fail(c checks.Check, msg, rec string, observed map[string]any) model.CheckResult {
	return checks.Fail(c, msg, rec, observed)
}

func effectiveRunAsUser(pod *corev1.Pod, ctr *corev1.Container) *int64 {
	if ctr.SecurityContext != nil && ctr.SecurityContext.RunAsUser != nil {
		return ctr.SecurityContext.RunAsUser
	}
	if pod.Spec.SecurityContext != nil && pod.Spec.SecurityContext.RunAsUser != nil {
		return pod.Spec.SecurityContext.RunAsUser
	}
	return nil
}

func effectiveRunAsNonRoot(pod *corev1.Pod, ctr *corev1.Container) *bool {
	if ctr.SecurityContext != nil && ctr.SecurityContext.RunAsNonRoot != nil {
		return ctr.SecurityContext.RunAsNonRoot
	}
	if pod.Spec.SecurityContext != nil && pod.Spec.SecurityContext.RunAsNonRoot != nil {
		return pod.Spec.SecurityContext.RunAsNonRoot
	}
	return nil
}

func containerNames(pod *corev1.Pod) []string {
	names := make([]string, len(pod.Spec.Containers))
	for i, c := range pod.Spec.Containers {
		names[i] = c.Name
	}
	return names
}

func joinNames(names []string) string {
	return strings.Join(names, ", ")
}

type resourceLimitsCheck struct{}

func (c *resourceLimitsCheck) ID() string               { return "security.resource-limits" }
func (c *resourceLimitsCheck) Name() string             { return "Resource limits defined" }
func (c *resourceLimitsCheck) Category() model.Category { return model.CategorySecurity }
func (c *resourceLimitsCheck) Evaluate(_ context.Context, pod *corev1.Pod) model.CheckResult {
	var missing []string
	for _, ctr := range pod.Spec.Containers {
		limits := ctr.Resources.Limits
		cpu := limits.Cpu()
		mem := limits.Memory()
		if (cpu == nil || cpu.IsZero()) && (mem == nil || mem.IsZero()) {
			missing = append(missing, ctr.Name)
		}
	}
	if len(missing) == 0 {
		return pass(c, "All containers define resource limits.", nil)
	}
	return warn(c,
		"Resource limits not configured for all containers.",
		"Define CPU and memory limits to reduce noisy-neighbor risk.",
		map[string]any{"containersWithoutLimits": missing},
	)
}
