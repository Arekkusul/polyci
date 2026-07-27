package main

import (
	"reflect"
	"testing"

	"github.com/Arekkusul/polyci/internal/config"
	"github.com/Arekkusul/polyci/internal/detect"
	"github.com/Arekkusul/polyci/internal/plan"
)

func TestMergeCSVAppendsTrimmedNonEmpty(t *testing.T) {
	cases := []struct {
		name string
		init []string
		csv  string
		want []string
	}{
		{"empty csv keeps slice", []string{"a"}, "", []string{"a"}},
		{"single value", nil, "test", []string{"test"}},
		{"comma separated", nil, "fmt,test", []string{"fmt", "test"}},
		{"trims spaces", nil, " fmt , test ", []string{"fmt", "test"}},
		{"drops empty fields", nil, "fmt,,,test,", []string{"fmt", "test"}},
		{"appends to existing", []string{"vet"}, "test", []string{"vet", "test"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := append([]string(nil), tc.init...)
			mergeCSV(&got, tc.csv)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("mergeCSV(%v, %q) = %v, want %v", tc.init, tc.csv, got, tc.want)
			}
		})
	}
}

// planWithFlags reproduces cmdRun's merge path (config → --only/--skip → build) without
// executing any tools, so we can assert the resulting pipeline from CLI-style flags.
func planWithFlags(t *testing.T, files map[string]string, only, skip string) []string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		writeFile(t, dir, name, body)
	}
	cfg, err := config.Load(dir)
	if err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	mergeCSV(&cfg.Only, only)
	mergeCSV(&cfg.Skip, skip)
	steps := plan.Build(dir, detect.Detect(dir), cfg)
	return names(steps)
}

func names(steps []plan.Step) []string {
	out := make([]string, len(steps))
	for i, s := range steps {
		out[i] = s.Name
	}
	return out
}

func TestRunOnlyFlagKeepsListedSteps(t *testing.T) {
	got := planWithFlags(t, map[string]string{"go.mod": "module x\n"}, "vet,test", "")
	if want := []string{"vet", "test"}; !reflect.DeepEqual(got, want) {
		t.Errorf("--only vet,test => %v, want %v", got, want)
	}
}

func TestRunSkipFlagDropsListedSteps(t *testing.T) {
	got := planWithFlags(t, map[string]string{"go.mod": "module x\n"}, "", "gofmt,vet")
	if want := []string{"build", "test"}; !reflect.DeepEqual(got, want) {
		t.Errorf("--skip gofmt,vet => %v, want %v", got, want)
	}
}

func TestRunOnlyThenSkipComposeInOrder(t *testing.T) {
	// applyConfig runs only-filter before skip-filter: keep {gofmt,vet,test} then drop vet.
	got := planWithFlags(t, map[string]string{"go.mod": "module x\n"}, "gofmt,vet,test", "vet")
	if want := []string{"gofmt", "test"}; !reflect.DeepEqual(got, want) {
		t.Errorf("--only gofmt,vet,test --skip vet => %v, want %v", got, want)
	}
}

func TestRunFlagsMergeWithConfigOnly(t *testing.T) {
	// .polyci.json already restricts to {vet,test}; --skip test on top leaves just vet.
	files := map[string]string{
		"go.mod":       "module x\n",
		".polyci.json": `{"only":["vet","test"]}`,
	}
	got := planWithFlags(t, files, "", "test")
	if want := []string{"vet"}; !reflect.DeepEqual(got, want) {
		t.Errorf("config only + --skip test => %v, want %v", got, want)
	}
}
