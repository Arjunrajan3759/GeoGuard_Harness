package audit_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"sync"
	"testing"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/audit"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
)

type shortWriter struct{}

func (shortWriter) Write(data []byte) (int, error) { return len(data) - 1, nil }

type errorWriter struct{}

func (errorWriter) Write([]byte) (int, error) { return 0, errors.New("sink failed") }
func TestAuditConcurrencyAndFailures(t *testing.T) {
	t.Parallel()
	var buffer bytes.Buffer
	logger, err := audit.New(&buffer)
	if err != nil {
		t.Fatal(err)
	}
	var workers sync.WaitGroup
	for range 32 {
		workers.Add(1)
		go func() {
			defer workers.Done()
			if err := logger.Write(audit.Record{Tool: "test", Status: gerr.StatusOK}); err != nil {
				t.Error(err)
			}
		}()
	}
	workers.Wait()
	lines := bytes.Split(bytes.TrimSpace(buffer.Bytes()), []byte{'\n'})
	if len(lines) != 32 {
		t.Fatal("interleaved/missing audit records")
	}
	for _, line := range lines {
		if !json.Valid(line) {
			t.Fatal("audit line invalid JSON")
		}
	}
	if _, err := audit.New(nil); err == nil {
		t.Fatal("nil writer accepted")
	}
	if err := (*audit.Logger)(nil).Write(audit.Record{}); err == nil {
		t.Fatal("nil logger accepted")
	}
	for _, writer := range []interface{ Write([]byte) (int, error) }{shortWriter{}, errorWriter{}} {
		l, err := audit.New(writer)
		if err != nil {
			t.Fatal(err)
		}
		if err := l.Write(audit.Record{}); err == nil {
			t.Fatal("write failure ignored")
		}
	}
	if err := logger.Write(audit.Record{DurationMS: math.NaN()}); err == nil {
		t.Fatal("invalid audit numeric data accepted")
	}
}
