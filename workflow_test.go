package main

import (
	"strings"
	"testing"

	"github.com/Arekkusul/polyci/internal/detect"
)

func TestWorkflowGoOnUbuntuInstallsAndRunsPolyci(t *testing.T) {
	yml := workflowYAML([]detect.Stack{detect.Go})
	for _, want := range []string{"runs-on: ubuntu-latest", "setup-go@v5",
		"go install github.com/Arekkusul/polyci@latest", "run: polyci run"} {
		if !strings.Contains(yml, want) {
			t.Errorf("workflow missing %q:\n%s", want, yml)
		}
	}
}

func TestWorkflowPythonAddsSetupPython(t *testing.T) {
	yml := workflowYAML([]detect.Stack{detect.Python})
	if !strings.Contains(yml, "setup-python@v5") || !strings.Contains(yml, "pip install pytest ruff mypy") {
		t.Errorf("python workflow incomplete:\n%s", yml)
	}
}

func TestWorkflowSwiftUsesMacRunner(t *testing.T) {
	yml := workflowYAML([]detect.Stack{detect.Swift})
	if !strings.Contains(yml, "runs-on: macos-14") {
		t.Errorf("swift should use macOS runner:\n%s", yml)
	}
}

func TestWorkflowNodeAddsNpmCi(t *testing.T) {
	yml := workflowYAML([]detect.Stack{detect.Node})
	if !strings.Contains(yml, "setup-node@v4") {
		t.Errorf("node workflow missing setup-node:\n%s", yml)
	}
	if !strings.Contains(yml, "npm ci") {
		t.Errorf("node workflow missing npm ci:\n%s", yml)
	}
}

func TestWorkflowRustAddsComponents(t *testing.T) {
	yml := workflowYAML([]detect.Stack{detect.Rust})
	if !strings.Contains(yml, "rustup component add clippy rustfmt") {
		t.Errorf("rust workflow missing components:\n%s", yml)
	}
}
