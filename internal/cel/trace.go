package cel

import (
	"fmt"
	"regexp"
	"strings"
)

var containerSizePattern = regexp.MustCompile(`object\.spec\.containers\.size\(\)`)

func extractObserved(podObject map[string]any, expression string) map[string]any {
	observed := map[string]any{}
	obj, ok := podObject["object"].(map[string]any)
	if !ok {
		return observed
	}
	spec, _ := obj["spec"].(map[string]any)
	if spec == nil {
		return observed
	}

	if containerSizePattern.MatchString(expression) {
		if containers, ok := spec["containers"].([]any); ok {
			observed["containerCount"] = len(containers)
		}
	}
	if strings.Contains(expression, "hostNetwork") {
		observed["hostNetwork"] = spec["hostNetwork"]
	}
	if strings.Contains(expression, "hostPID") {
		observed["hostPID"] = spec["hostPID"]
	}
	if strings.Contains(expression, "hostIPC") {
		observed["hostIPC"] = spec["hostIPC"]
	}
	if strings.Contains(expression, "hostUsers") {
		observed["hostUsers"] = spec["hostUsers"]
	}
	if strings.Contains(expression, "restartPolicy") {
		observed["restartPolicy"] = spec["restartPolicy"]
	}
	if strings.Contains(expression, "runAsNonRoot") {
		if sc, ok := spec["securityContext"].(map[string]any); ok {
			observed["runAsNonRoot"] = sc["runAsNonRoot"]
		}
	}
	if md, ok := obj["metadata"].(map[string]any); ok {
		if strings.Contains(expression, "metadata.name") {
			observed["name"] = md["name"]
		}
		if strings.Contains(expression, "metadata.namespace") {
			observed["namespace"] = md["namespace"]
		}
	}
	return observed
}

func formatEvaluation(expression string, observed map[string]any, result bool) string {
	if count, ok := observed["containerCount"]; ok && containerSizePattern.MatchString(expression) {
		return fmt.Sprintf("%v <= threshold in %s => %v", count, expression, result)
	}
	if len(observed) > 0 {
		return fmt.Sprintf("observed=%v; expression=%q => %v", observed, expression, result)
	}
	return fmt.Sprintf("%q => %v", expression, result)
}

// ExtractObservedForTests exposes trace observation logic for unit tests.
func ExtractObservedForTests(podObject map[string]any, expression string) map[string]any {
	return extractObserved(podObject, expression)
}
