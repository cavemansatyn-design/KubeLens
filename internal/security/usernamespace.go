package security

import (
	"context"

	corev1 "k8s.io/api/core/v1"

	"github.com/kubelens/kubelens/internal/model"
)

type userNamespaceCheck struct{}

func (c *userNamespaceCheck) ID() string               { return "security.user-namespace" }
func (c *userNamespaceCheck) Name() string             { return "User namespace configuration" }
func (c *userNamespaceCheck) Category() model.Category { return model.CategorySecurity }
func (c *userNamespaceCheck) Evaluate(_ context.Context, pod *corev1.Pod) model.CheckResult {
	enabled := userNamespaceEnabled(pod)
	hostUsers := hostUsersValue(pod)

	if enabled && pod.Spec.HostNetwork {
		return fail(c,
			"Incompatible configuration: hostUsers=false with hostNetwork=true.",
			"User namespaces cannot be used with host networking on supported Kubernetes versions.",
			map[string]any{"hostUsers": false, "hostNetwork": true},
		)
	}

	if enabled {
		return pass(c,
			"User namespace enabled (hostUsers=false). Security checks involving container root identity should be interpreted differently from a Pod using the host user namespace.",
			map[string]any{"hostUsers": hostUsers, "userNamespaceEnabled": true},
		)
	}

	if pod.Spec.HostUsers == nil {
		return warn(c,
			"User namespace not enabled.",
			"Consider setting hostUsers=false to opt into user namespace isolation where supported.",
			map[string]any{"hostUsers": nil, "userNamespaceEnabled": false},
		)
	}

	return warn(c,
		"Pod uses the host user namespace (hostUsers=true).",
		"Review whether user namespace isolation is appropriate for this workload.",
		map[string]any{"hostUsers": hostUsers, "userNamespaceEnabled": false},
	)
}
