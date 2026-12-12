// Command geoguard provides semantic geometry tools, a synthetic demo, and offline evaluation.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/audit"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/mcp"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/tools"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)

	err := run(ctx, os.Args[1:], os.Stdin, os.Stdout, os.Stderr)
	stop()
	if err != nil {
		slog.New(slog.NewJSONHandler(os.Stderr, nil)).Error("geoguard failed", "error", err)
		os.Exit(1)
	}
}
func run(ctx context.Context, args []string, input io.Reader, output, diagnostics io.Writer) (err error) {
	defer func() {
		if errors.Is(err, flag.ErrHelp) {
			err = nil
		}
	}()
	if len(args) == 1 && (isHelp(args[0]) || args[0] == "help") {
		_, err = io.WriteString(output, topUsage)
		return err
	}
	if len(args) > 0 {
		switch args[0] {
		case "version", "--version":
			if len(args) == 2 && isHelp(args[1]) {
				_, err = io.WriteString(output, "Usage: geoguard version\nPrint build version and platform.\n")
				return err
			}
			if len(args) != 1 {
				return fmt.Errorf("version accepts no arguments")
			}
			_, err := io.WriteString(output, buildVersion())
			return err
		case "config":
			if len(args) == 2 && isHelp(args[1]) {
				args = []string{"config", "validate", args[1]}
			}
			return validateConfig(ctx, args[1:], output, diagnostics)
		case "schema":
			if len(args) == 2 && isHelp(args[1]) {
				args = []string{"schema", "export", args[1]}
			}
			if len(args) < 2 || args[1] != "export" {
				return fmt.Errorf("try geoguard schema export")
			}
			return runSchemaExport(ctx, args[2:], output, diagnostics)
		case "demo":
			return runDemo(ctx, args[1:], output, diagnostics)
		case "schemas":
			return runSchemaExport(ctx, args[1:], output, diagnostics)
		}
	}
	if len(args) > 0 && args[0] == "eval" {
		return runEval(ctx, args[1:], output, diagnostics)
	}
	if len(args) == 0 || (args[0] != "serve" && args[0] != "mcp") {
		if _, err := io.WriteString(diagnostics, topUsage); err != nil {
			return err
		}
		return fmt.Errorf("expected version, demo, schema export, config validate, eval, serve or mcp; try geoguard demo")
	}
	flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
	flags.SetOutput(diagnostics)
	path := flags.String("config", "", "calibration YAML override; default embedded DEMO ONLY")
	address := new(string)
	if args[0] == "serve" {
		address = flags.String("http", "", "optional HTTP listen address, e.g. 127.0.0.1:8080")
	}
	auditPath := flags.String("audit", "", "optional audit JSONL path; default stderr")
	timeout := flags.Duration("timeout", 2*time.Second, "per-request processing timeout")
	if err := parseCLIFlags(flags, args[1:], output, diagnostics); err != nil {
		return err
	}
	if flags.NArg() != 0 || *timeout <= 0 {
		return fmt.Errorf("timeout must be positive, and positional arguments are forbidden; try serve --config PATH")
	}
	cfg, err := loadCLIConfig(*path)
	if err != nil {
		return err
	}
	sink := diagnostics
	if *auditPath != "" {
		// #nosec G304 G703 -- Explicit user-selected CLI audit destination, not an agent-controlled path.
		file, openErr := os.OpenFile(*auditPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
		if openErr != nil {
			return openErr
		}
		defer func() { err = errors.Join(err, file.Close()) }()
		sink = file
	}
	logger, err := audit.New(sink)
	if err != nil {
		return err
	}
	dispatcher, err := tools.New(cfg, logger)
	if err != nil {
		return err
	}
	if *address != "" {
		return serveHTTP(ctx, *address, newHTTPHandler(dispatcher.DispatchEnvelope, dispatcher.Reject, *timeout))
	}
	if args[0] == "mcp" {
		return mcp.Serve(ctx, input, output, dispatcher, strings.TrimPrefix(strings.Fields(buildVersion())[1], "v"), *timeout)
	}
	return serveStdio(ctx, input, output, dispatcher, *timeout)
}
