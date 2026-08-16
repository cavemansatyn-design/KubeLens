package cli_test

import (
	"bytes"
	"path/filepath"
	"testing"

	"github.com/kubelens/kubelens/internal/cli"
)

func TestAnalyzeInsecureExample(t *testing.T) {
	cli.SetExitFunc(func(code int) {
		if code == 0 {
			t.Fatalf("expected non-zero exit code for insecure pod")
		}
	})
	t.Cleanup(func() { cli.SetExitFunc(nil) })

	root := cli.NewRootCommand()
	buf := bytes.NewBuffer(nil)
	root.SetOut(buf)
	root.SetErr(buf)
	example := filepath.Join("..", "..", "examples", "insecure-pod.yaml")
	root.SetArgs([]string{"analyze", example, "--no-color"})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(buf.Bytes(), []byte("KubeLens")) {
		t.Fatalf("unexpected output: %s", buf.String())
	}
}

func TestPolicyValidate(t *testing.T) {
	root := cli.NewRootCommand()
	buf := bytes.NewBuffer(nil)
	root.SetOut(buf)
	policy := filepath.Join("..", "..", "examples", "policies", "basic.yaml")
	root.SetArgs([]string{"policy", "validate", policy})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
}

func TestVersion(t *testing.T) {
	root := cli.NewRootCommand()
	buf := bytes.NewBuffer(nil)
	root.SetOut(buf)
	root.SetArgs([]string{"version"})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
}
