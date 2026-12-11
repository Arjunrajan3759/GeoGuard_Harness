package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/tools"
)

func TestDemoQuickStart(t *testing.T) {
	t.Parallel()
	// Run in the root, without changing process-wide cwd used by parallel tests.
	command := exec.Command("go", "run", "./cmd/geoguard", "demo")
	command.Dir = "../.."
	var output, diagnostics bytes.Buffer
	command.Stdout = &output
	command.Stderr = &diagnostics
	if err := command.Run(); err != nil {
		t.Fatalf("%v: %s", err, diagnostics.String())
	}
	var response struct {
		Status  gerr.Status `json:"status"`
		Command struct {
			Frame    string     `json:"frame_id"`
			Position [3]float64 `json:"position_m"`
			Order    string     `json:"quaternion_order"`
		} `json:"backend_command"`
	}
	if err := json.Unmarshal(output.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response.Status != gerr.StatusOK || response.Command.Frame != "robot_base" || response.Command.Order != "WXYZ" || response.Command.Position != [3]float64{.5, 0, .46} {
		t.Fatalf("unexpected demo: %s", output.String())
	}
	if count := bytes.Count(diagnostics.Bytes(), []byte("\n")); count != 3 {
		t.Fatalf("want three audited calls, got %d", count)
	}
}
func TestDemoAndSchemaErrors(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	if err := runDemo(context.Background(), []string{"extra"}, &out, &out); err == nil {
		t.Fatal("extra args accepted")
	}
	if err := runDemo(context.Background(), []string{"--config", "missing.yaml"}, &out, &out); err == nil {
		t.Fatal("missing explicit calibration accepted")
	}
	if err := runSchemas(context.Background(), []string{"extra"}, &out); err == nil {
		t.Fatal("extra schema args accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := runSchemas(ctx, nil, &out); err == nil {
		t.Fatal("cancel ignored")
	}
	d, _ := service(t)
	bad := tools.TriangulateRequest{Observations: []tools.Observation{{CameraID: "unknown"}}}
	response, err := scriptedPick(context.Background(), d, bad)
	if err == nil || response.Command() != nil {
		t.Fatal("unsafe failed pick")
	}
	if response, err := scriptedPick(ctx, d, bad); err == nil || response.Command() != nil {
		t.Fatal("cancelled pick")
	}
}
func TestFunctionSchemas(t *testing.T) {
	t.Parallel()
	var output bytes.Buffer
	if err := run(context.Background(), []string{"schemas"}, nil, &output, &output); err != nil {
		t.Fatal(err)
	}
	var definitions []FunctionDefinition
	if err := json.Unmarshal(output.Bytes(), &definitions); err != nil {
		t.Fatal(err)
	}
	schemas, err := tools.Schemas()
	if err != nil {
		t.Fatal(err)
	}
	if len(definitions) != 3 {
		t.Fatal("missing tools")
	}
	for _, definition := range definitions {
		if definition.Function.Description != tools.ToolDescriptions()[definition.Function.Name] {
			t.Fatal("function description differs from shared catalog")
		}
		if definition.Type != "function" || definition.Function.Description == "" || !json.Valid(definition.Function.Parameters) {
			t.Fatal("invalid function")
		}
		var a, b tools.Schema
		if err := json.Unmarshal(definition.Function.Parameters, &a); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(schemas[definition.Function.Name], &b); err != nil {
			t.Fatal(err)
		}
		x, _ := json.Marshal(a)
		y, _ := json.Marshal(b)
		if !bytes.Equal(x, y) {
			t.Fatal("exported schema drift")
		}
	}
	// Exercise a writer failure without writing repository artifacts.
	f, err := os.Create(filepath.Join(t.TempDir(), "closed"))
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	if err := runSchemas(context.Background(), nil, f); err == nil {
		t.Fatal("write error ignored")
	}
}
