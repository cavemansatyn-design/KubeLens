package policy_test

import (
	"testing"

	"github.com/kubelens/kubelens/internal/policy"
)

func TestValidatePolicy(t *testing.T) {
	valid := `
apiVersion: kubelens.dev/v1alpha1
kind: Policy
metadata:
  name: demo
spec:
  checks:
    - name: no-host-network
      expression: object.spec.hostNetwork != true
      severity: error
`
	if _, err := policy.Parse([]byte(valid)); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidateDuplicateCheckNames(t *testing.T) {
	invalid := `
apiVersion: kubelens.dev/v1alpha1
kind: Policy
metadata:
  name: demo
spec:
  checks:
    - name: dup
      expression: "true"
      severity: error
    - name: dup
      expression: "true"
      severity: warning
`
	if _, err := policy.Parse([]byte(invalid)); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestValidateMissingSeverity(t *testing.T) {
	invalid := `
apiVersion: kubelens.dev/v1alpha1
kind: Policy
metadata:
  name: demo
spec:
  checks:
    - name: bad
      expression: "true"
      severity: critical
`
	if _, err := policy.Parse([]byte(invalid)); err == nil {
		t.Fatal("expected validation error")
	}
}
