package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/Arekkusul/polyci/internal/detect"
	"github.com/Arekkusul/polyci/internal/plan"
)

// writeFile creates dir/name (with parents) holding body, failing the test on error.
func writeFile(t *testing.T, dir, name, body string) {
	t.Helper()
	full := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// cmdLine returns the "name: full command" line for each planned step, so tests can
// assert the whole pipeline (order, per-step command) in one readable slice.
func cmdLines(steps []plan.Step) []string {
	out := make([]string, len(steps))
	for i, s := range steps {
		out[i] = s.Name + ": " + strings.Join(s.Command, " ")
	}
	return out
}

// buildFixture writes the given marker/support files into a fresh temp dir and returns
// the plan produced through the same path the CLI uses (config.Load → detect → plan.Build).
func buildFixture(t *testing.T, files map[string]string) ([]detect.Stack, []plan.Step) {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		writeFile(t, dir, name, body)
	}
	stacks, _, steps, err := loadPlan(dir)
	if err != nil {
		t.Fatalf("loadPlan(%s): %v", dir, err)
	}
	return stacks, steps
}

func TestFixtureGoRepo(t *testing.T) {
	stacks, steps := buildFixture(t, map[string]string{
		"go.mod": "module example.com/x\n\ngo 1.26\n",
	})
	if want := []detect.Stack{detect.Go}; !reflect.DeepEqual(stacks, want) {
		t.Fatalf("stacks = %v, want %v", stacks, want)
	}
	want := []string{
		"gofmt: gofmt -l .",
		"vet: go vet ./...",
		"build: go build ./...",
		"test: go test ./...",
	}
	if got := cmdLines(steps); !reflect.DeepEqual(got, want) {
		t.Errorf("go pipeline =\n%v\nwant\n%v", got, want)
	}
}

func TestFixtureRustRepo(t *testing.T) {
	stacks, steps := buildFixture(t, map[string]string{
		"Cargo.toml": "[package]\nname = \"x\"\n",
	})
	if want := []detect.Stack{detect.Rust}; !reflect.DeepEqual(stacks, want) {
		t.Fatalf("stacks = %v, want %v", stacks, want)
	}
	want := []string{
		"fmt: cargo fmt --all -- --check",
		"clippy: cargo clippy --all-targets -- -D warnings",
		"build: cargo build",
		"test: cargo test",
	}
	if got := cmdLines(steps); !reflect.DeepEqual(got, want) {
		t.Errorf("rust pipeline =\n%v\nwant\n%v", got, want)
	}
}

func TestFixtureNodeRepo(t *testing.T) {
	stacks, steps := buildFixture(t, map[string]string{
		"package.json": `{"scripts":{"lint":"eslint .","typecheck":"tsc --noEmit","build":"tsc","test":"vitest"}}`,
	})
	if want := []detect.Stack{detect.Node}; !reflect.DeepEqual(stacks, want) {
		t.Fatalf("stacks = %v, want %v", stacks, want)
	}
	// No lockfile → npm install; scripts drive lint/typecheck/build/test in fixed order.
	want := []string{
		"install: npm install",
		"lint: npm run lint",
		"typecheck: npm run typecheck",
		"build: npm run build",
		"test: npm test",
	}
	if got := cmdLines(steps); !reflect.DeepEqual(got, want) {
		t.Errorf("node pipeline =\n%v\nwant\n%v", got, want)
	}
}

func TestFixtureNodeRepoWithLockfileUsesCI(t *testing.T) {
	_, steps := buildFixture(t, map[string]string{
		"package.json":      `{"scripts":{"test":"vitest"}}`,
		"package-lock.json": "{}",
	})
	want := []string{"install: npm ci", "test: npm test"}
	if got := cmdLines(steps); !reflect.DeepEqual(got, want) {
		t.Errorf("node+lockfile pipeline =\n%v\nwant\n%v", got, want)
	}
}

func TestFixturePythonRequirementsOnly(t *testing.T) {
	stacks, steps := buildFixture(t, map[string]string{
		"requirements.txt": "requests\n",
	})
	if want := []detect.Stack{detect.Python}; !reflect.DeepEqual(stacks, want) {
		t.Fatalf("stacks = %v, want %v", stacks, want)
	}
	// No pyproject → no ruff/mypy; pytest falls back to python3.
	want := []string{"pytest: python3 -m pytest"}
	if got := cmdLines(steps); !reflect.DeepEqual(got, want) {
		t.Errorf("python pipeline =\n%v\nwant\n%v", got, want)
	}
}

func TestFixturePythonFullTooling(t *testing.T) {
	stacks, steps := buildFixture(t, map[string]string{
		"pyproject.toml":    "[tool.ruff]\n\n[tool.mypy]\n",
		"mypkg/__init__.py": "",
	})
	if want := []detect.Stack{detect.Python}; !reflect.DeepEqual(stacks, want) {
		t.Fatalf("stacks = %v, want %v", stacks, want)
	}
	want := []string{
		"ruff: python3 -m ruff check .",
		"mypy: python3 -m mypy mypkg",
		"pytest: python3 -m pytest",
	}
	if got := cmdLines(steps); !reflect.DeepEqual(got, want) {
		t.Errorf("python full pipeline =\n%v\nwant\n%v", got, want)
	}
}

func TestFixtureSwiftRepo(t *testing.T) {
	stacks, steps := buildFixture(t, map[string]string{
		"Package.swift": "// swift-tools-version:5.9\n",
	})
	if want := []detect.Stack{detect.Swift}; !reflect.DeepEqual(stacks, want) {
		t.Fatalf("stacks = %v, want %v", stacks, want)
	}
	want := []string{"build: swift build"}
	if got := cmdLines(steps); !reflect.DeepEqual(got, want) {
		t.Errorf("swift pipeline =\n%v\nwant\n%v", got, want)
	}
}

func TestFixtureCMakeRepo(t *testing.T) {
	stacks, steps := buildFixture(t, map[string]string{
		"CMakeLists.txt": "cmake_minimum_required(VERSION 3.20)\n",
	})
	if want := []detect.Stack{detect.CMake}; !reflect.DeepEqual(stacks, want) {
		t.Fatalf("stacks = %v, want %v", stacks, want)
	}
	want := []string{
		"cmake: cmake -S . -B build",
		"build: cmake --build build",
		"ctest: ctest --test-dir build --output-on-failure",
	}
	if got := cmdLines(steps); !reflect.DeepEqual(got, want) {
		t.Errorf("cmake pipeline =\n%v\nwant\n%v", got, want)
	}
}

func TestFixturePolyglotGoNodeOrderedAndConcatenated(t *testing.T) {
	stacks, steps := buildFixture(t, map[string]string{
		"go.mod":       "module example.com/x\n\ngo 1.26\n",
		"package.json": `{"scripts":{"test":"vitest"}}`,
	})
	// detect.order fixes Go before Node regardless of which marker was written first.
	if want := []detect.Stack{detect.Go, detect.Node}; !reflect.DeepEqual(stacks, want) {
		t.Fatalf("stacks = %v, want %v", stacks, want)
	}
	want := []string{
		"gofmt: gofmt -l .",
		"vet: go vet ./...",
		"build: go build ./...",
		"test: go test ./...",
		"install: npm install",
		"test: npm test",
	}
	if got := cmdLines(steps); !reflect.DeepEqual(got, want) {
		t.Errorf("polyglot pipeline =\n%v\nwant\n%v", got, want)
	}
}

func TestFixtureEmptyRepoHasNoStacksOrSteps(t *testing.T) {
	stacks, steps := buildFixture(t, map[string]string{})
	if len(stacks) != 0 || len(steps) != 0 {
		t.Errorf("empty repo: stacks=%v steps=%v, want none", stacks, cmdLines(steps))
	}
}
