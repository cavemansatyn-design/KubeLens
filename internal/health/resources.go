package health

import (
	corev1 "k8s.io/api/core/v1"
)

func containersMissingResourceLimits(pod *corev1.Pod) []string {
	var missing []string
	for _, ctr := range pod.Spec.Containers {
		limits := ctr.Resources.Limits
		cpu := limits.Cpu()
		mem := limits.Memory()
		if (cpu == nil || cpu.IsZero()) && (mem == nil || mem.IsZero()) {
			missing = append(missing, ctr.Name)
		}
	}
	return missing
}

func containersMissingResourceRequests(pod *corev1.Pod) []string {
	var missing []string
	for _, ctr := range pod.Spec.Containers {
		requests := ctr.Resources.Requests
		cpu := requests.Cpu()
		mem := requests.Memory()
		if (cpu == nil || cpu.IsZero()) && (mem == nil || mem.IsZero()) {
			missing = append(missing, ctr.Name)
		}
	}
	return missing
}
