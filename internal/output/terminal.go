package output

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/kubelens/kubelens/internal/model"
)

// Format selects the report renderer.
type Format string

const (
	FormatTerminal Format = "terminal"
	FormatJSON     Format = "json"
)

// Render writes an analysis report using the selected format.
func Render(w io.Writer, report *model.AnalysisReport, format Format, color bool, verbose bool) error {
	switch format {
	case FormatJSON:
		return renderJSON(w, report)
	case FormatTerminal:
		return renderTerminal(w, report, color, verbose)
	default:
		return fmt.Errorf("unsupported output format %q", format)
	}
}

func renderJSON(w io.Writer, report *model.AnalysisReport) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(report)
}

func renderTerminal(w io.Writer, report *model.AnalysisReport, color bool, verbose bool) error {
	b := &builder{w: w, color: color, verbose: verbose}
	b.line("------------------------------------------------------------")
	b.line("KubeLens")
	b.line("Kubernetes Pod Diagnostics")
	b.line("------------------------------------------------------------")
	b.blank()
	b.section("Pod")
	b.kv("Name", report.Resource.Name)
	b.kv("Namespace", report.Resource.Namespace)
	b.kv("Containers", fmt.Sprintf("%d", report.Resource.Containers))
	b.blank()

	sections := []struct {
		title    string
		category model.Category
	}{
		{"HEALTH", model.CategoryHealth},
		{"SECURITY", model.CategorySecurity},
		{"POLICY", model.CategoryPolicy},
	}
	for _, sec := range sections {
		checks := filterCategory(report.Checks, sec.category)
		if len(checks) == 0 {
			continue
		}
		b.section(sec.title)
		for _, check := range checks {
			b.check(check)
		}
		b.blank()
	}

	b.section("SUMMARY")
	b.blank()
	b.line(fmt.Sprintf("  %d checks", report.Summary.Total))
	b.line(fmt.Sprintf("  %d passed", report.Summary.Passed))
	if report.Summary.Warnings > 0 {
		b.line(fmt.Sprintf("  %d warnings", report.Summary.Warnings))
	}
	if report.Summary.Failed > 0 {
		b.line(fmt.Sprintf("  %d failed", report.Summary.Failed))
	}
	if report.Summary.Errors > 0 {
		b.line(fmt.Sprintf("  %d errors", report.Summary.Errors))
	}
	b.blank()
	b.line("Recommendation:")
	rec := recommendation(report.Summary)
	b.line("  " + rec)
	b.blank()
	b.line("------------------------------------------------------------")
	return nil
}

// Exit codes for CLI commands.
const (
	ExitOK    = 0
	ExitFail  = 1
	ExitError = 2
)

// ExitCode maps an analysis report to a process exit code.
func ExitCode(report *model.AnalysisReport, strict bool) int {
	if report == nil {
		return ExitError
	}
	if report.Summary.Errors > 0 {
		return ExitError
	}
	if report.Summary.Failed > 0 {
		return ExitFail
	}
	if strict && report.Summary.Warnings > 0 {
		return ExitFail
	}
	return ExitOK
}

func filterCategory(checks []model.CheckResult, cat model.Category) []model.CheckResult {
	var out []model.CheckResult
	for _, c := range checks {
		if c.Category == cat {
			out = append(out, c)
		}
	}
	return out
}

func recommendation(s model.Summary) string {
	if s.Errors > 0 {
		return "Resolve policy compilation or evaluation errors before deploying."
	}
	if s.Failed > 0 {
		return "Fix the failed checks before deploying this Pod."
	}
	if s.Warnings > 0 {
		return "Review warnings and harden the Pod configuration where appropriate."
	}
	return "No blocking issues detected by KubeLens checks."
}

type builder struct {
	w       io.Writer
	color   bool
	verbose bool
}

func (b *builder) line(s string) {
	fmt.Fprintln(b.w, s)
}

func (b *builder) blank() {
	fmt.Fprintln(b.w)
}

func (b *builder) section(title string) {
	b.line(title)
}

func (b *builder) kv(key, value string) {
	b.line(fmt.Sprintf("  %-11s %s", key, value))
}

func (b *builder) check(c model.CheckResult) {
	symbol := statusSymbol(c.Status, b.color)
	name := c.Name
	if c.Status != model.StatusPass {
		name = adjustName(c)
	}
	b.line(fmt.Sprintf("  %s %s", symbol, name))
	if c.Message != "" && c.Status != model.StatusPass {
		for _, line := range wrap(c.Message, 4) {
			b.line(line)
		}
	}
	if c.Recommendation != "" && c.Status != model.StatusPass {
		for _, line := range wrap(c.Recommendation, 4) {
			b.line(line)
		}
	}
	if b.verbose && c.Trace != nil {
		b.line("    Trace:")
		b.line(fmt.Sprintf("      Expression: %s", c.Trace.Expression))
		if len(c.Trace.Observed) > 0 {
			b.line(fmt.Sprintf("      Observed: %v", c.Trace.Observed))
		}
		if c.Trace.Evaluation != "" {
			b.line(fmt.Sprintf("      Evaluation: %s", c.Trace.Evaluation))
		}
		if c.Trace.Decision != "" {
			b.line(fmt.Sprintf("      Decision: %s", c.Trace.Decision))
		}
	}
}

func adjustName(c model.CheckResult) string {
	switch c.ID {
	case "health.readiness-probe":
		return "Readiness probe missing"
	case "security.run-as-non-root":
		return "Runs as root"
	default:
		return c.Name
	}
}

func statusSymbol(status model.Status, color bool) string {
	switch status {
	case model.StatusPass:
		return colorize("✓", "32", color)
	case model.StatusWarn:
		return colorize("⚠", "33", color)
	case model.StatusFail:
		return colorize("✗", "31", color)
	case model.StatusError:
		return colorize("!", "31", color)
	default:
		return "-"
	}
}

func colorize(s, code string, enabled bool) string {
	if !enabled || !supportsColor() {
		return s
	}
	return fmt.Sprintf("\x1b[%sm%s\x1b[0m", code, s)
}

func supportsColor() bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	return true
}

func wrap(text string, indent int) []string {
	prefix := strings.Repeat(" ", indent)
	words := strings.Fields(text)
	if len(words) == 0 {
		return nil
	}
	var lines []string
	current := prefix + words[0]
	for _, w := range words[1:] {
		candidate := current + " " + w
		if len(candidate) > 78 {
			lines = append(lines, current)
			current = prefix + w
			continue
		}
		current = candidate
	}
	lines = append(lines, current)
	return lines
}
