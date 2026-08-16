package cel_test

import (
	"context"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/kubelens/kubelens/internal/cel"
	"github.com/kubelens/kubelens/internal/model"
	"github.com/kubelens/kubelens/internal/policy"
)

func TestCompileInvalidExpression(t *testing.T) {
	e := cel.NewEvaluator()
	_, err := e.Compile(`1 + "string"`)
	if err == nil {
		t.Fatal("expected compile error")
	}
}

func TestEvaluateContainerCount(t *testing.T) {
	e := cel.NewEvaluator()
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "app"},
		Spec: corev1.PodSpec{
			Containers: make([]corev1.Container, 7),
		},
	}
	for i := range pod.Spec.Containers {
		pod.Spec.Containers[i].Name = "c"
		pod.Spec.Containers[i].Image = "img:1"
	}
	pol := &policy.Policy{
		Metadata: policy.Metadata{Name: "test"},
		Spec: policy.Spec{
			Checks: []policy.Check{{
				Name:       "replicas-limit",
				Expression: `object.spec.containers.size() <= 5`,
				Severity:   policy.SeverityError,
				Message:    "too many containers",
			}},
		},
	}
	results, err := e.EvaluatePolicyForPod(context.Background(), pod, pol)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("got %d results", len(results))
	}
	if results[0].Status != model.StatusFail {
		t.Fatalf("status = %q, want fail", results[0].Status)
	}
	if results[0].Trace == nil || results[0].Trace.Decision != "FAIL" {
		t.Fatalf("unexpected trace: %+v", results[0].Trace)
	}
}

func TestEvaluateHostNetworkPass(t *testing.T) {
	e := cel.NewEvaluator()
	pod := &corev1.Pod{
		Spec: corev1.PodSpec{
			Containers: []corev1.Container{{Name: "app", Image: "app:1"}},
		},
	}
	pol := &policy.Policy{
		Metadata: policy.Metadata{Name: "test"},
		Spec: policy.Spec{
			Checks: []policy.Check{{
				Name:       "no-host-network",
				Expression: `!(has(object.spec.hostNetwork) && object.spec.hostNetwork == true)`,
				Severity:   policy.SeverityError,
			}},
		},
	}
	results, err := e.EvaluatePolicyForPod(context.Background(), pod, pol)
	if err != nil {
		t.Fatal(err)
	}
	if results[0].Status != model.StatusPass {
		t.Fatalf("status = %q, want pass", results[0].Status)
	}
}
