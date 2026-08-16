package security_test

import (
	"context"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/kubelens/kubelens/internal/model"
	"github.com/kubelens/kubelens/internal/security"
)

func findCheck(t *testing.T, id string) interface {
	Evaluate(context.Context, *corev1.Pod) model.CheckResult
} {
	t.Helper()
	for _, c := range security.AllChecks() {
		if c.ID() == id {
			return c
		}
	}
	t.Fatalf("check %q not found", id)
	return nil
}

func TestRunAsNonRootFail(t *testing.T) {
	check := findCheck(t, "security.run-as-non-root")
	pod := &corev1.Pod{
		Spec: corev1.PodSpec{
			Containers: []corev1.Container{{Name: "app", Image: "app:1"}},
		},
	}
	result := check.Evaluate(context.Background(), pod)
	if result.Status != model.StatusFail {
		t.Fatalf("status = %q, want fail", result.Status)
	}
}

func TestRunAsNonRootPassWithUserNamespace(t *testing.T) {
	check := findCheck(t, "security.run-as-non-root")
	falseVal := false
	pod := &corev1.Pod{
		Spec: corev1.PodSpec{
			HostUsers: &falseVal,
			Containers: []corev1.Container{{
				Name:  "app",
				Image: "app:1",
				SecurityContext: &corev1.SecurityContext{
					RunAsUser: int64Ptr(0),
				},
			}},
		},
	}
	result := check.Evaluate(context.Background(), pod)
	if result.Status != model.StatusPass {
		t.Fatalf("status = %q, want pass", result.Status)
	}
}

func TestPrivilegedContainer(t *testing.T) {
	check := findCheck(t, "security.privileged")
	trueVal := true
	pod := &corev1.Pod{
		Spec: corev1.PodSpec{
			Containers: []corev1.Container{{
				Name:  "app",
				Image: "app:1",
				SecurityContext: &corev1.SecurityContext{
					Privileged: &trueVal,
				},
			}},
		},
	}
	result := check.Evaluate(context.Background(), pod)
	if result.Status != model.StatusFail {
		t.Fatalf("status = %q, want fail", result.Status)
	}
}

func TestUserNamespaceIncompatibleHostNetwork(t *testing.T) {
	check := findCheck(t, "security.user-namespace")
	falseVal := false
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "bad"},
		Spec: corev1.PodSpec{
			HostUsers:   &falseVal,
			HostNetwork: true,
			Containers:  []corev1.Container{{Name: "app", Image: "app:1"}},
		},
	}
	result := check.Evaluate(context.Background(), pod)
	if result.Status != model.StatusFail {
		t.Fatalf("status = %q, want fail", result.Status)
	}
}

func TestDangerousCapabilities(t *testing.T) {
	check := findCheck(t, "security.capabilities")
	pod := &corev1.Pod{
		Spec: corev1.PodSpec{
			Containers: []corev1.Container{{
				Name:  "app",
				Image: "app:1",
				SecurityContext: &corev1.SecurityContext{
					Capabilities: &corev1.Capabilities{
						Add: []corev1.Capability{"SYS_ADMIN"},
					},
				},
			}},
		},
	}
	result := check.Evaluate(context.Background(), pod)
	if result.Status != model.StatusFail {
		t.Fatalf("status = %q, want fail", result.Status)
	}
}

func int64Ptr(v int64) *int64 { return &v }
