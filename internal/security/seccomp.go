package security

import (
	"context"

	corev1 "k8s.io/api/core/v1"

	"github.com/kubelens/kubelens/internal/model"
)

type seccompCheck struct{}

func (c *seccompCheck) ID() string               { return "security.seccomp" }
func (c *seccompCheck) Name() string             { return "Seccomp profile configured" }
func (c *seccompCheck) Category() model.Category { return model.CategorySecurity }
func (c *seccompCheck) Evaluate(_ context.Context, pod *corev1.Pod) model.CheckResult {
	podProfile := podSeccompProfile(pod.Spec.SecurityContext)
	if podProfile != "" && podProfile != string(corev1.SeccompProfileTypeUnconfined) {
		return pass(c, "Pod-level seccomp profile is configured.", map[string]any{"profile": podProfile})
	}

	var unset []string
	for _, ctr := range pod.Spec.Containers {
		profile := containerSeccompProfile(ctr.SecurityContext)
		if profile == "" || profile == string(corev1.SeccompProfileTypeUnconfined) {
			unset = append(unset, ctr.Name)
		}
	}
	if len(unset) == 0 {
		return pass(c, "All containers use a restricted seccomp profile.", nil)
	}
	return warn(c,
		"Seccomp profile is not explicitly restricted for all containers.",
		"Use RuntimeDefault or a custom restricted seccomp profile.",
		map[string]any{"containersWithoutProfile": unset},
	)
}

func podSeccompProfile(sc *corev1.PodSecurityContext) string {
	if sc == nil || sc.SeccompProfile == nil {
		return ""
	}
	return string(sc.SeccompProfile.Type)
}

func containerSeccompProfile(sc *corev1.SecurityContext) string {
	if sc == nil || sc.SeccompProfile == nil {
		return ""
	}
	return string(sc.SeccompProfile.Type)
}
