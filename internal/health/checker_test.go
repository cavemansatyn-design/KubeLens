package health_test

import (
	"context"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/kubelens/kubelens/internal/health"
	"github.com/kubelens/kubelens/internal/model"
)

func TestReadinessProbeMissing(t *testing.T) {
	checks := health.AllChecks()
	var probeCheck interface {
		Evaluate(context.Context, *corev1.Pod) model.CheckResult
	}
	for _, c := range checks {
		if c.ID() == "health.readiness-probe" {
			probeCheck = c
			break
		}
	}
	if probeCheck == nil {
		t.Fatal("readiness probe check not found")
	}

	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "app"},
		Spec: corev1.PodSpec{
			Containers: []corev1.Container{{Name: "app", Image: "app:1"}},
		},
	}
	result := probeCheck.Evaluate(context.Background(), pod)
	if result.Status != model.StatusFail {
		t.Fatalf("status = %q, want fail", result.Status)
	}
}

func TestResourceLimitsConfigured(t *testing.T) {
	checks := health.AllChecks()
	var limitsCheck interface {
		Evaluate(context.Context, *corev1.Pod) model.CheckResult
	}
	for _, c := range checks {
		if c.ID() == "health.resource-limits" {
			limitsCheck = c
			break
		}
	}
	pod := &corev1.Pod{
		Spec: corev1.PodSpec{
			Containers: []corev1.Container{{
				Name:  "app",
				Image: "app:1",
				Resources: corev1.ResourceRequirements{
					Limits: corev1.ResourceList{},
				},
			}},
		},
	}
	result := limitsCheck.Evaluate(context.Background(), pod)
	if result.Status != model.StatusWarn {
		t.Fatalf("status = %q, want warn", result.Status)
	}
}
