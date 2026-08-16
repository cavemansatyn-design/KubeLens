package input

import (
	"fmt"
	"os"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime/serializer"
	"k8s.io/client-go/kubernetes/scheme"
)

// LoadPodFromFile reads a Pod manifest from a YAML or JSON file.
func LoadPodFromFile(path string) (*corev1.Pod, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}
	return ParsePod(data)
}

// ParsePod decodes a Pod manifest from YAML or JSON bytes.
func ParsePod(data []byte) (*corev1.Pod, error) {
	decode := serializer.NewCodecFactory(scheme.Scheme).UniversalDeserializer()
	obj, gvk, err := decode.Decode(data, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("decode manifest: %w", err)
	}
	pod, ok := obj.(*corev1.Pod)
	if !ok {
		return nil, fmt.Errorf("expected Pod, got %s", gvk.String())
	}
	return pod, nil
}
