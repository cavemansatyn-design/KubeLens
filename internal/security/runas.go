package security

import (
	"context"
	"fmt"

	corev1 "k8s.io/api/core/v1"

	"github.com/kubelens/kubelens/internal/model"
)

type runAsNonRootCheck struct{}

func (c *runAsNonRootCheck) ID() string               { return "security.run-as-non-root" }
func (c *runAsNonRootCheck) Name() string             { return "Runs as non-root" }
func (c *runAsNonRootCheck) Category() model.Category { return model.CategorySecurity }
func (c *runAsNonRootCheck) Evaluate(_ context.Context, pod *corev1.Pod) model.CheckResult {
	userns := userNamespaceEnabled(pod)
	var failing []string
	for _, ctr := range pod.Spec.Containers {
		nonRoot := effectiveRunAsNonRoot(pod, &ctr)
		runAsUser := effectiveRunAsUser(pod, &ctr)
		if nonRoot != nil && *nonRoot {
			continue
		}
		if runAsUser != nil && *runAsUser != 0 {
			continue
		}
		if userns {
			continue
		}
		failing = append(failing, ctr.Name)
	}
	if len(failing) == 0 {
		msg := "Containers are configured to run as non-root."
		if userns {
			msg = "User namespace is enabled; root inside the container is mapped differently on the host."
		}
		return pass(c, msg, map[string]any{"hostUsers": hostUsersValue(pod), "userNamespaceEnabled": userns})
	}
	observed := map[string]any{"containers": failing}
	if runAs := effectiveRunAsUser(pod, &pod.Spec.Containers[0]); runAs != nil {
		observed["runAsUser"] = *runAs
	}
	return fail(c,
		"Container runs as root or does not explicitly configure a non-root user.",
		"Set runAsNonRoot=true or configure a non-root runAsUser.",
		observed,
	)
}

type runAsUserCheck struct{}

func (c *runAsUserCheck) ID() string               { return "security.run-as-user" }
func (c *runAsUserCheck) Name() string             { return "RunAsUser configured safely" }
func (c *runAsUserCheck) Category() model.Category { return model.CategorySecurity }
func (c *runAsUserCheck) Evaluate(_ context.Context, pod *corev1.Pod) model.CheckResult {
	userns := userNamespaceEnabled(pod)
	var rootContainers []string
	var unset []string
	for _, ctr := range pod.Spec.Containers {
		runAsUser := effectiveRunAsUser(pod, &ctr)
		if runAsUser == nil {
			unset = append(unset, ctr.Name)
			continue
		}
		if *runAsUser == 0 && !userns {
			rootContainers = append(rootContainers, ctr.Name)
		}
	}
	if len(rootContainers) > 0 {
		return fail(c,
			fmt.Sprintf("Container(s) run as UID 0: %s.", joinNames(rootContainers)),
			"Use a non-zero runAsUser or enable a user namespace with hostUsers=false.",
			map[string]any{"runAsUser": 0, "containers": rootContainers},
		)
	}
	if len(unset) > 0 {
		return warn(c,
			"runAsUser is not explicitly set for all containers.",
			"Set an explicit non-root runAsUser for predictable identity.",
			map[string]any{"containersWithoutRunAsUser": unset},
		)
	}
	return pass(c, "All containers use an explicit non-root runAsUser.", nil)
}

func hostUsersValue(pod *corev1.Pod) any {
	if pod.Spec.HostUsers == nil {
		return nil
	}
	return *pod.Spec.HostUsers
}
