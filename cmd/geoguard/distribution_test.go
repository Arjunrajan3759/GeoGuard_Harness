package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"runtime/debug"
	"strings"
	"testing"
)

func TestVersionFormatting(t *testing.T) {
	t.Parallel()
	info := &debug.BuildInfo{GoVersion: "go1.22.12", Main: debug.Module{Version: "v0.3.0-rc1"}, Settings: []debug.BuildSetting{{Key: "vcs.revision", Value: "abc"}, {Key: "vcs.time", Value: "2026-12-11T00:00:00Z"}}}
	for _, tc := range []struct {
		name   string
		stamps versionStamp
		info   *debug.BuildInfo
		want   string
	}{
		{"unset", versionStamp{}, nil, "geoguard v0.0.0-dev commit=unknown date=unknown go=test-go target=test-os/test-arch\n"},
		{"fallback", versionStamp{}, info, "geoguard v0.3.0-rc1 commit=abc date=2026-12-11T00:00:00Z go=go1.22.12 target=test-os/test-arch\n"},
		{"stamped", versionStamp{"0.3.0", "def", "date"}, info, "geoguard v0.3.0 commit=def date=date go=go1.22.12 target=test-os/test-arch\n"},
		{"devel", versionStamp{}, &debug.BuildInfo{Main: debug.Module{Version: "(devel)"}}, "geoguard v0.0.0-dev commit=unknown date=unknown go=test-go target=test-os/test-arch\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := formatVersion(tc.stamps, tc.info, "test-go", "test-os", "test-arch"); got != tc.want {
				t.Fatalf("got %q want %q", got, tc.want)
			}
		})
	}
	for _, args := range [][]string{{"version"}, {"--version"}} {
		var out bytes.Buffer
		if err := run(context.Background(), args, nil, &out, io.Discard); err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(out.String(), "geoguard v") {
			t.Fatal(out.String())
		}
	}
}

func TestStandaloneHelper(t *testing.T) {
	if os.Getenv("GEOGUARD_STANDALONE") != "1" {
		return
	}
	args := strings.Split(os.Getenv("GEOGUARD_ARGUMENTS"), "|")
	if err := run(context.Background(), args, strings.NewReader("{\"tool\":\"list_capabilities\",\"arguments\":{}}\n"), os.Stdout, os.Stderr); err != nil {
		t.Fatal(err)
	}
}

func TestStandaloneEmptyDirectory(t *testing.T) {
	t.Parallel()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, args := range []string{"demo", "serve", "eval", "schema|export", "version"} {
		t.Run(args, func(t *testing.T) {
			directory := t.TempDir()
			command := exec.Command(executable, "-test.run=^TestStandaloneHelper$")
			command.Dir = directory
			command.Env = append(os.Environ(), "GEOGUARD_STANDALONE=1", "GEOGUARD_ARGUMENTS="+args, "PATH="+directory)
			var out, diagnostics bytes.Buffer
			command.Stdout = &out
			command.Stderr = &diagnostics
			if err := command.Run(); err != nil {
				t.Fatalf("%v: %s %s", err, out.String(), diagnostics.String())
			}
			if args == "demo" || args == "serve" {
				line := bytes.SplitN(out.Bytes(), []byte("\n"), 2)[0]
				if !json.Valid(line) || !bytes.Contains(line, []byte(`"status":"ok"`)) {
					t.Fatalf("bad response %s", line)
				}
			}
			if args == "eval" {
				// #nosec G304 -- Report under this test-owned temporary directory.
				data, err := os.ReadFile(directory + "/reports/phase-8.json")
				if err != nil {
					t.Fatal(err)
				}
				if !bytes.Contains(data, []byte("Working-tree provenance unavailable")) {
					t.Fatal("missing standalone disclosure")
				}
			}
		})
	}
}

func TestConfigAndSchemaCommands(t *testing.T) {
	t.Parallel()
	for _, args := range [][]string{{"config", "validate", "--config", "../../configs/demo.yaml"}, {"schema", "export"}} {
		if err := run(context.Background(), args, nil, io.Discard, io.Discard); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{{"config"}, {"config", "validate"}, {"config", "validate", "--config", "missing"}, {"schema"}, {"schema", "invalid"}, {"version", "extra"}, {"--version", "extra"}} {
		if err := run(context.Background(), args, nil, io.Discard, io.Discard); err == nil {
			t.Fatalf("accepted %v", args)
		}
	}
}
