package detect

import (
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
)

func touch(t *testing.T, dir, name string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestDetectSingleStack(t *testing.T) {
	cases := map[string]Stack{
		"go.mod":           Go,
		"pyproject.toml":   Python,
		"requirements.txt": Python,
		"Cargo.toml":       Rust,
		"package.json":     Node,
		"Package.swift":    Swift,
		"CMakeLists.txt":   CMake,
	}
	for marker, want := range cases {
		dir := t.TempDir()
		touch(t, dir, marker)
		got := Detect(dir)
		if len(got) != 1 || got[0] != want {
			t.Errorf("marker %s: got %v, want [%s]", marker, got, want)
		}
	}
}

func TestDetectPolyglotIsOrdered(t *testing.T) {
	dir := t.TempDir()
	touch(t, dir, "package.json")
	touch(t, dir, "go.mod")
	touch(t, dir, "Cargo.toml")
	got := Detect(dir)
	want := []Stack{Go, Rust, Node} // fixed order, not insertion order
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestDetectNoneOnEmptyDir(t *testing.T) {
	if got := Detect(t.TempDir()); len(got) != 0 {
		t.Errorf("empty dir: got %v, want none", got)
	}
}

func TestDetectIgnoresDirectoryNamedLikeMarker(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "go.mod"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := Detect(dir); len(got) != 0 {
		t.Errorf("directory marker should not count: got %v", got)
	}
}

func TestMarkersReturnsDefensiveCopy(t *testing.T) {
	got := Markers(CMake)
	got[0] = "tampered"
	if again := Markers(CMake); again[0] != "CMakeLists.txt" {
		t.Errorf("mutating Markers result leaked into package state: %v", again)
	}
}

func TestDetectConcurrentIsConsistent(t *testing.T) {
	dir := t.TempDir()
	touch(t, dir, "CMakeLists.txt")
	touch(t, dir, "go.mod")
	want := []Stack{Go, CMake}

	var wg sync.WaitGroup
	errs := make(chan string, 64)
	for i := 0; i < 64; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if got := Detect(dir); !reflect.DeepEqual(got, want) {
				errs <- "unexpected stacks"
			}
			m := Markers(CMake)
			m[0] = "tampered" // must not affect other goroutines
		}()
	}
	wg.Wait()
	close(errs)
	if len(errs) > 0 {
		t.Errorf("%d concurrent Detect calls returned inconsistent stacks", len(errs))
	}
}

// Detection is deliberately non-recursive: a marker inside a dependency or
// virtualenv directory must not add a stack to the project that contains it.
func TestDetectIgnoresMarkersInSubdirectories(t *testing.T) {
	dir := t.TempDir()
	touch(t, dir, "pyproject.toml")
	nested := filepath.Join(dir, "node_modules", "dep")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	touch(t, nested, "package.json")
	got := Detect(dir)
	if len(got) != 1 || got[0] != Python {
		t.Errorf("nested package.json: got %v, want [python]", got)
	}
}
