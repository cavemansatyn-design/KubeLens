package input_test

import (
	"testing"

	corev1 "k8s.io/api/core/v1"

	"github.com/kubelens/kubelens/internal/input"
)

func TestParsePod(t *testing.T) {
	data := []byte(`apiVersion: v1
kind: Pod
metadata:
  name: demo
spec:
  containers:
    - name: app
      image: app:1
`)
	pod, err := input.ParsePod(data)
	if err != nil {
		t.Fatal(err)
	}
	if pod.Name != "demo" {
		t.Fatalf("name = %q", pod.Name)
	}
	if len(pod.Spec.Containers) != 1 {
		t.Fatalf("containers = %d", len(pod.Spec.Containers))
	}
	if pod.Spec.Containers[0].Image != "app:1" {
		t.Fatalf("image = %q", pod.Spec.Containers[0].Image)
	}
	_ = corev1.RestartPolicyAlways
}
