package main

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestResolveShortReportPath(t *testing.T) {
	t.Parallel()
	long := filepath.Join(t.TempDir(), "long directory name for provenance")
	if err := os.Mkdir(long, 0700); err != nil {
		t.Fatal(err)
	}
	input, err := syscall.UTF16PtrFromString(long)
	if err != nil {
		t.Fatal(err)
	}
	buffer := make([]uint16, 32768)
	length, err := syscall.GetShortPathName(input, &buffer[0], 32768)
	if err != nil {
		t.Fatal(err)
	}
	short := syscall.UTF16ToString(buffer[:length])
	if short == long {
		t.Skip("filesystem has 8.3 names disabled")
	}
	for _, suffix := range []string{"report.json", "missing/report.md"} {
		got, err := resolveReportPath(filepath.Join(short, suffix))
		if err != nil {
			t.Fatal(err)
		}
		want, err := resolveReportPath(filepath.Join(long, suffix))
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Fatalf("short path resolved to %q, long path to %q", got, want)
		}
	}
}
