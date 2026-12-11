package main

import (
	"bytes"
	"context"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/tools"
	"strings"
	"testing"
	"time"
)

func TestStdioInputNewlinesAndPayloadBoundary(t *testing.T) {
	t.Parallel()
	for _, ending := range []string{"\n", "\r\n"} {
		d, log := service(t)
		line := `{"tool":"list_capabilities","arguments":{}}`
		line += strings.Repeat(" ", tools.MaxPayloadBytes-len(line))
		var output bytes.Buffer
		if err := serveStdio(context.Background(), strings.NewReader(line+ending), &output, d, time.Second); err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(output.Bytes(), []byte(`"status":"ok"`)) || bytes.Contains(output.Bytes(), []byte("\r\n")) || bytes.Count(output.Bytes(), []byte{'\n'}) != 1 {
			t.Fatal("newline/boundary regression")
		}
		if bytes.Contains(log.Bytes(), []byte("\r\n")) || bytes.Count(log.Bytes(), []byte{'\n'}) != 1 {
			t.Fatal("audit must write LF")
		}
	}
}
