package cel

import (
	"encoding/json"
	"fmt"

	corev1 "k8s.io/api/core/v1"
)

// PodObject exposes a documented subset of Pod fields to CEL as `object`.
// See docs/policies.md for the supported field list.
func PodObject(pod *corev1.Pod) (map[string]any, error) {
	data, err := json.Marshal(pod)
	if err != nil {
		return nil, fmt.Errorf("marshal pod: %w", err)
	}
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("unmarshal pod: %w", err)
	}
	return map[string]any{"object": raw}, nil
}

// SupportedFields documents fields commonly used in policies.
var SupportedFields = []string{
	"object.metadata.name",
	"object.metadata.namespace",
	"object.metadata.labels",
	"object.spec.containers",
	"object.spec.containers.size()",
	"object.spec.initContainers",
	"object.spec.hostNetwork",
	"object.spec.hostPID",
	"object.spec.hostIPC",
	"object.spec.hostUsers",
	"object.spec.restartPolicy",
	"object.spec.securityContext",
	"object.spec.containers[].securityContext",
	"object.spec.containers[].resources",
	"object.spec.containers[].image",
	"object.spec.containers[].ports",
}
