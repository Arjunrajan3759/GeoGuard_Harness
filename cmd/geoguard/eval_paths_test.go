package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestResolveReportPath(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	for _, name := range []string{"report.json", "missing/nested/report.md", "space name.json", "quoted\"name.md"} {
		t.Run(name, func(t *testing.T) {
			if strings.Contains(name, "\"") && os.PathSeparator == '\\' {
				return // Windows forbids quotes in file names.
			}
			got, err := resolveReportPath(filepath.Join(root, filepath.FromSlash(name)))
			if err != nil {
				t.Fatal(err)
			}
			canonicalRoot, err := filepath.EvalSymlinks(root)
			if err != nil {
				t.Fatal(err)
			}
			want := filepath.Join(canonicalRoot, filepath.FromSlash(name))
			if got != want {
				t.Fatalf("resolved %q, want %q", got, want)
			}
		})
	}
}

func TestResolveReportPathAlias(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	physical := filepath.Join(root, "physical")
	alias := filepath.Join(root, "alias")
	if err := os.Mkdir(physical, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(physical, alias); err != nil {
		if os.PathSeparator == '\\' {
			t.Skipf("symlink privilege unavailable; Windows 8.3 regression covers aliases: %v", err)
		}
		t.Fatal(err)
	}
	for _, suffix := range []string{"reports/report.json", "reports/report.md"} {
		got, err := resolveReportPath(filepath.Join(alias, suffix))
		if err != nil {
			t.Fatal(err)
		}
		want, err := resolveReportPath(filepath.Join(physical, suffix))
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Fatalf("alias resolved to %q, physical path to %q", got, want)
		}
	}
}

// Porcelain spelling is deliberately not an input to provenance: Git applies
// literal pathspecs before it quotes/escapes paths. Exercise both synthetic
// spellings, including C-style quoted output, as destination fixtures.
func TestReportPorcelainPathVariants(t *testing.T) {
	t.Parallel()
	for _, line := range []string{" M reports/phase-8.json", ` M "reports\\phase-8.json"`, `?? "reports/space name.md"`, `?? "reports\\space name.md"`} {
		name := line[3:]
		if strings.HasPrefix(name, `"`) {
			var err error
			name, err = strconv.Unquote(name)
			if err != nil {
				t.Fatal(err)
			}
		}
		name = strings.ReplaceAll(name, `\`, "/")
		root := t.TempDir()
		got, err := resolveReportPath(filepath.Join(root, filepath.FromSlash(name)))
		if err != nil {
			t.Fatal(err)
		}
		canonicalRoot, err := filepath.EvalSymlinks(root)
		if err != nil {
			t.Fatal(err)
		}
		relative, err := filepath.Rel(canonicalRoot, got)
		if err != nil || filepath.ToSlash(relative) != name {
			t.Fatalf("porcelain %q: relative=%q error=%v", line, relative, err)
		}
	}
}
