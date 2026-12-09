package testutil_test

import (
	"encoding/json"
	"io"
	"os/exec"
	"strings"
	"testing"
)

func TestKernelImportIsolation(t *testing.T) {
	t.Parallel()
	roots := []string{"gerr", "geom", "frames", "camera", "triangulate", "gates", "presets", "safety"}
	module := "github.com/Arjunrajan3759/GeoGuard_Harness/internal/"
	allowed := make(map[string]bool)
	args := []string{"list", "-deps", "-json"}
	for _, name := range roots {
		allowed[module+name] = true
		args = append(args, module+name)
	}
	output, err := exec.Command("go", args...).Output()
	if err != nil {
		t.Fatal(err)
	}
	decoder := json.NewDecoder(strings.NewReader(string(output)))
	seen := make(map[string]bool)
	for {
		var pkg struct {
			ImportPath string
			Standard   bool
			Imports    []string
		}
		err := decoder.Decode(&pkg)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if pkg.Standard {
			continue
		}
		if !allowed[pkg.ImportPath] {
			t.Fatalf("kernel transitively imports forbidden package %s", pkg.ImportPath)
		}
		seen[pkg.ImportPath] = true
		for _, dependency := range pkg.Imports {
			if strings.HasPrefix(dependency, module) && !allowed[dependency] {
				t.Fatalf("kernel imports non-kernel %s", dependency)
			}
		}
	}
	for path := range allowed {
		if !seen[path] {
			t.Errorf("kernel package missing: %s", path)
		}
	}
}
