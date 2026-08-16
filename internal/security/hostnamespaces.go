package security

import (
	"context"

	corev1 "k8s.io/api/core/v1"

	"github.com/kubelens/kubelens/internal/model"
)

type hostNetworkCheck struct{}

func (c *hostNetworkCheck) ID() string               { return "security.host-network" }
func (c *hostNetworkCheck) Name() string             { return "Host networking disabled" }
func (c *hostNetworkCheck) Category() model.Category { return model.CategorySecurity }
func (c *hostNetworkCheck) Evaluate(_ context.Context, pod *corev1.Pod) model.CheckResult {
	if !pod.Spec.HostNetwork {
		return pass(c, "Host networking is disabled.", map[string]any{"hostNetwork": false})
	}
	return fail(c,
		"Pod uses host networking.",
		"Disable hostNetwork unless the workload requires direct host network access.",
		map[string]any{"hostNetwork": true},
	)
}

type hostPIDCheck struct{}

func (c *hostPIDCheck) ID() string               { return "security.host-pid" }
func (c *hostPIDCheck) Name() string             { return "Host PID namespace disabled" }
func (c *hostPIDCheck) Category() model.Category { return model.CategorySecurity }
func (c *hostPIDCheck) Evaluate(_ context.Context, pod *corev1.Pod) model.CheckResult {
	if !pod.Spec.HostPID {
		return pass(c, "Host PID namespace is disabled.", map[string]any{"hostPID": false})
	}
	return fail(c,
		"Pod shares the host PID namespace.",
		"Set hostPID to false unless required.",
		map[string]any{"hostPID": true},
	)
}

type hostIPCCheck struct{}

func (c *hostIPCCheck) ID() string               { return "security.host-ipc" }
func (c *hostIPCCheck) Name() string             { return "Host IPC namespace disabled" }
func (c *hostIPCCheck) Category() model.Category { return model.CategorySecurity }
func (c *hostIPCCheck) Evaluate(_ context.Context, pod *corev1.Pod) model.CheckResult {
	if !pod.Spec.HostIPC {
		return pass(c, "Host IPC namespace is disabled.", map[string]any{"hostIPC": false})
	}
	return fail(c,
		"Pod shares the host IPC namespace.",
		"Set hostIPC to false unless required.",
		map[string]any{"hostIPC": true},
	)
}
