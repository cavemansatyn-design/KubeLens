package health

import (
	"context"
	"fmt"

	corev1 "k8s.io/api/core/v1"

	"github.com/kubelens/kubelens/internal/checks"
	"github.com/kubelens/kubelens/internal/model"
)

// AllChecks returns the built-in health checks in stable order.
func AllChecks() []checks.Check {
	return []checks.Check{
		&imageCheck{},
		&containerPortCheck{},
		&readinessProbeCheck{},
		&livenessProbeCheck{},
		&resourceRequestsCheck{},
		&resourceLimitsCheck{},
		&duplicateNamesCheck{},
		&restartPolicyCheck{},
	}
}

type imageCheck struct{}

func (c *imageCheck) ID() string                   { return "health.image-specified" }
func (c *imageCheck) Name() string                 { return "Image specified" }
func (c *imageCheck) Category() model.Category     { return model.CategoryHealth }
func (c *imageCheck) Evaluate(_ context.Context, pod *corev1.Pod) model.CheckResult {
	for i, ctr := range pod.Spec.Containers {
		if ctr.Image == "" {
			return model.CheckResult{
				ID: c.ID(), Category: c.Category(), Name: c.Name(),
				Status:  model.StatusFail,
				Message: fmt.Sprintf("Container %q has no image configured.", ctr.Name),
				Observed: map[string]any{
					"container": ctr.Name,
					"index":     i,
				},
				Recommendation: "Set a container image reference.",
			}
		}
	}
	return checks.Pass(c, "All containers specify an image.")
}

type containerPortCheck struct{}

func (c *containerPortCheck) ID() string               { return "health.container-port" }
func (c *containerPortCheck) Name() string             { return "Container port configured" }
func (c *containerPortCheck) Category() model.Category { return model.CategoryHealth }
func (c *containerPortCheck) Evaluate(_ context.Context, pod *corev1.Pod) model.CheckResult {
	if len(pod.Spec.Containers) == 0 {
		return checks.Skip(c, "No containers defined.")
	}
	for _, ctr := range pod.Spec.Containers {
		if len(ctr.Ports) > 0 {
			return checks.Pass(c, "At least one container exposes a port.")
		}
	}
	return checks.Warn(c,
		"No container ports are configured.",
		"Configure container ports if the workload receives network traffic.",
		map[string]any{"containers": len(pod.Spec.Containers)},
	)
}

type readinessProbeCheck struct{}

func (c *readinessProbeCheck) ID() string               { return "health.readiness-probe" }
func (c *readinessProbeCheck) Name() string             { return "Readiness probe configured" }
func (c *readinessProbeCheck) Category() model.Category { return model.CategoryHealth }
func (c *readinessProbeCheck) Evaluate(_ context.Context, pod *corev1.Pod) model.CheckResult {
	missing := missingProbes(pod, func(ctr corev1.Container) bool { return ctr.ReadinessProbe == nil })
	if len(missing) == 0 {
		return checks.Pass(c, "All containers have readiness probes.")
	}
	return checks.Fail(c,
		"Readiness probe missing.",
		"A readiness probe helps Kubernetes determine when the application is ready to receive traffic.",
		map[string]any{"containersWithoutProbe": missing},
	)
}

type livenessProbeCheck struct{}

func (c *livenessProbeCheck) ID() string               { return "health.liveness-probe" }
func (c *livenessProbeCheck) Name() string             { return "Liveness probe configured" }
func (c *livenessProbeCheck) Category() model.Category { return model.CategoryHealth }
func (c *livenessProbeCheck) Evaluate(_ context.Context, pod *corev1.Pod) model.CheckResult {
	missing := missingProbes(pod, func(ctr corev1.Container) bool { return ctr.LivenessProbe == nil })
	if len(missing) == 0 {
		return checks.Pass(c, "All containers have liveness probes.")
	}
	return checks.Warn(c,
		"Liveness probe not configured for all containers.",
		"Consider adding liveness probes so Kubernetes can restart unhealthy containers.",
		map[string]any{"containersWithoutProbe": missing},
	)
}

type resourceRequestsCheck struct{}

func (c *resourceRequestsCheck) ID() string               { return "health.resource-requests" }
func (c *resourceRequestsCheck) Name() string             { return "Resource requests configured" }
func (c *resourceRequestsCheck) Category() model.Category { return model.CategoryHealth }
func (c *resourceRequestsCheck) Evaluate(_ context.Context, pod *corev1.Pod) model.CheckResult {
	missing := containersMissingResourceRequests(pod)
	if len(missing) == 0 {
		return checks.Pass(c, "All containers define resource requests.")
	}
	return checks.Warn(c,
		"Resource requests not configured for all containers.",
		"Define CPU and memory requests to help the scheduler place the Pod.",
		map[string]any{"containersWithoutRequests": missing},
	)
}

type resourceLimitsCheck struct{}

func (c *resourceLimitsCheck) ID() string               { return "health.resource-limits" }
func (c *resourceLimitsCheck) Name() string             { return "Resource limits configured" }
func (c *resourceLimitsCheck) Category() model.Category { return model.CategoryHealth }
func (c *resourceLimitsCheck) Evaluate(_ context.Context, pod *corev1.Pod) model.CheckResult {
	missing := containersMissingResourceLimits(pod)
	if len(missing) == 0 {
		return checks.Pass(c, "All containers define resource limits.")
	}
	return checks.Warn(c,
		"Resource limits not configured for all containers.",
		"Recommendation: define CPU and memory limits.",
		map[string]any{"containersWithoutLimits": missing},
	)
}

type duplicateNamesCheck struct{}

func (c *duplicateNamesCheck) ID() string               { return "health.duplicate-container-names" }
func (c *duplicateNamesCheck) Name() string             { return "Unique container names" }
func (c *duplicateNamesCheck) Category() model.Category { return model.CategoryHealth }
func (c *duplicateNamesCheck) Evaluate(_ context.Context, pod *corev1.Pod) model.CheckResult {
	seen := map[string]int{}
	var dups []string
	for _, ctr := range pod.Spec.Containers {
		seen[ctr.Name]++
		if seen[ctr.Name] == 2 {
			dups = append(dups, ctr.Name)
		}
	}
	if len(dups) == 0 {
		return checks.Pass(c, "Container names are unique.")
	}
	return checks.Fail(c,
		"Duplicate container names detected.",
		"Each container in a Pod must have a unique name.",
		map[string]any{"duplicates": dups},
	)
}

type restartPolicyCheck struct{}

func (c *restartPolicyCheck) ID() string               { return "health.restart-policy" }
func (c *restartPolicyCheck) Name() string             { return "Restart policy appropriate" }
func (c *restartPolicyCheck) Category() model.Category { return model.CategoryHealth }
func (c *restartPolicyCheck) Evaluate(_ context.Context, pod *corev1.Pod) model.CheckResult {
	policy := pod.Spec.RestartPolicy
	if policy == "" {
		policy = corev1.RestartPolicyAlways
	}
	if policy == corev1.RestartPolicyAlways || policy == corev1.RestartPolicyOnFailure || policy == corev1.RestartPolicyNever {
		return checks.Pass(c, fmt.Sprintf("Restart policy is %q.", policy))
	}
	return checks.Fail(c,
		fmt.Sprintf("Unsupported restart policy %q.", policy),
		"Use Always, OnFailure, or Never.",
		map[string]any{"restartPolicy": string(policy)},
	)
}

func missingProbes(pod *corev1.Pod, fn func(corev1.Container) bool) []string {
	var missing []string
	for _, ctr := range pod.Spec.Containers {
		if fn(ctr) {
			missing = append(missing, ctr.Name)
		}
	}
	return missing
}
