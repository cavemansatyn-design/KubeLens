package kubernetes_test

import (
	"context"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"

	"github.com/kubelens/kubelens/internal/kubernetes"
)

func TestGetPod(t *testing.T) {
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "demo", Namespace: "default"},
		Spec: corev1.PodSpec{
			Containers: []corev1.Container{{Name: "app", Image: "app:1"}},
		},
	}
	client := fake.NewSimpleClientset(pod)
	kube := kubernetes.NewClientWithInterface(client)

	got, err := kube.GetPod(context.Background(), "default", "demo")
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "demo" {
		t.Fatalf("name = %q", got.Name)
	}
}

func TestGetPodNotFound(t *testing.T) {
	client := fake.NewSimpleClientset()
	kube := kubernetes.NewClientWithInterface(client)
	_, err := kube.GetPod(context.Background(), "default", "missing")
	if err == nil {
		t.Fatal("expected error")
	}
}
