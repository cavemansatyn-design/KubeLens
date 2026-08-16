package policy

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	APIVersion = "kubelens.dev/v1alpha1"
	Kind       = "Policy"
)

// Severity defines how a failed expression is reported.
type Severity string

const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
)

// Check defines a CEL policy rule.
type Check struct {
	Name        string   `yaml:"name"`
	Description string   `yaml:"description,omitempty"`
	Expression  string   `yaml:"expression"`
	Severity    Severity `yaml:"severity"`
	Message     string   `yaml:"message,omitempty"`
}

// Spec holds policy checks.
type Spec struct {
	Checks []Check `yaml:"checks"`
}

// Metadata holds policy metadata.
type Metadata struct {
	Name string `yaml:"name"`
}

// Policy is the kubelens.dev/v1alpha1 Policy document.
type Policy struct {
	APIVersion string   `yaml:"apiVersion"`
	Kind       string   `yaml:"kind"`
	Metadata   Metadata `yaml:"metadata"`
	Spec       Spec     `yaml:"spec"`
}

// Load reads and parses a policy file from disk.
func Load(path string) (*Policy, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}
	return Parse(data)
}

// Parse unmarshals policy YAML bytes.
func Parse(data []byte) (*Policy, error) {
	var p Policy
	if err := yaml.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("parse yaml: %w", err)
	}
	if err := Validate(&p); err != nil {
		return nil, err
	}
	return &p, nil
}

// Validate checks policy structure and fields.
func Validate(p *Policy) error {
	if p == nil {
		return fmt.Errorf("policy is nil")
	}
	if p.APIVersion != APIVersion {
		return fmt.Errorf("unsupported apiVersion %q (expected %q)", p.APIVersion, APIVersion)
	}
	if p.Kind != Kind {
		return fmt.Errorf("unsupported kind %q (expected %q)", p.Kind, Kind)
	}
	if strings.TrimSpace(p.Metadata.Name) == "" {
		return fmt.Errorf("metadata.name is required")
	}
	if len(p.Spec.Checks) == 0 {
		return fmt.Errorf("spec.checks must contain at least one check")
	}
	seen := map[string]struct{}{}
	for i, check := range p.Spec.Checks {
		if strings.TrimSpace(check.Name) == "" {
			return fmt.Errorf("spec.checks[%d].name is required", i)
		}
		if _, ok := seen[check.Name]; ok {
			return fmt.Errorf("duplicate check name %q", check.Name)
		}
		seen[check.Name] = struct{}{}
		if strings.TrimSpace(check.Expression) == "" {
			return fmt.Errorf("check %q: expression is required", check.Name)
		}
		switch check.Severity {
		case SeverityError, SeverityWarning:
		default:
			return fmt.Errorf("check %q: severity must be %q or %q", check.Name, SeverityError, SeverityWarning)
		}
	}
	return nil
}
