package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestEvalProvenanceHelper(t *testing.T) {
	if os.Getenv("GEOGUARD_PROVENANCE_HELPER") != "1" {
		return
	}
	if err := runEval(context.Background(), []string{"--tasks", "50", "--seed", "0", "--out", "reports/phase-8"}, os.Stdout, os.Stderr); err != nil {
		t.Fatal(err)
	}
}
func TestEvalIgnoresOnlyOwnReportFiles(t *testing.T) {
	t.Parallel()
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	clone := filepath.Join(t.TempDir(), "clone")
	// #nosec G204 -- Local repository root and t.TempDir destination; no shell or external URL.
	if output, err := exec.Command("git", "clone", "--quiet", "--no-hardlinks", root, clone).CombinedOutput(); err != nil {
		t.Fatalf("clone: %v: %s", err, output)
	}
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	runHelper := func() []byte {
		t.Helper()
		command := exec.Command(executable, "-test.run=^TestEvalProvenanceHelper$")
		command.Dir = clone
		command.Env = append(os.Environ(), "GEOGUARD_PROVENANCE_HELPER=1")
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("eval: %v: %s", err, output)
		}
		// #nosec G304 -- Exact report path under this test's private cloned repository.
		data, err := os.ReadFile(filepath.Join(clone, "reports", "phase-8.json"))
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	first, second := runHelper(), runHelper()
	t.Cleanup(func() {
		if !t.Failed() {
			return
		}
		command := exec.Command("git", "status", "--porcelain", "--untracked-files=all")
		command.Dir = clone
		status, statusErr := command.CombinedOutput()
		t.Logf("git status --porcelain: %q (error: %v)", strings.Split(strings.TrimSuffix(string(status), "\n"), "\n"), statusErr)
		t.Logf("ignored eval destinations: %q", []string{"reports/phase-8.json", "reports/phase-8.md"})
		for i, data := range [][]byte{first, second} {
			var provenance struct {
				Dirty bool `json:"working_tree_dirty"`
			}
			decodeErr := json.Unmarshal(data, &provenance)
			t.Logf("report %d computed dirty=%v (decode error: %v)", i+1, provenance.Dirty, decodeErr)
		}
	})
	if !bytes.Equal(first, second) {
		t.Fatal("evaluation outputs polluted their own Git provenance")
	}
	var report struct {
		Dirty bool `json:"working_tree_dirty"`
	}
	if err := json.Unmarshal(first, &report); err != nil {
		t.Fatal(err)
	}
	if report.Dirty {
		t.Fatal("clean source reported dirty")
	}
	if err := os.WriteFile(filepath.Join(clone, "unrelated-source.txt"), []byte("source change"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(runHelper(), &report); err != nil {
		t.Fatal(err)
	}
	if !report.Dirty {
		t.Fatal("unrelated source dirtiness hidden")
	}
	if err := os.Remove(filepath.Join(clone, "unrelated-source.txt")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(clone, "README.md"), []byte("tracked source change\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(runHelper(), &report); err != nil {
		t.Fatal(err)
	}
	if !report.Dirty {
		t.Fatal("tracked source dirtiness hidden")
	}
}
