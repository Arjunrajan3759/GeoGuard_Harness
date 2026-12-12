package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
)

const topUsage = `Usage: geoguard <command> [flags]

Commands:
  demo      Run a synthetic DEMO ONLY pick without hardware actuation
  eval      Evaluate scripted arms, an opt-in model, or recorded transcripts
  serve     Serve semantic JSON tools over stdio or optional HTTP
  mcp       Serve semantic tools over MCP stdio
  schema    Export tool schemas (schema export --help lists formats and flags)
  config    Validate calibration YAML (config validate --config FILE)
  version   Print build version and platform

Use geoguard <command> --help for command flags.
`

func isHelp(arg string) bool { return arg == "-h" || arg == "--help" }

// parseCLIFlags keeps successful help on stdout and parse failures on stderr.
// Only flag parsing is buffered; serving and audit writers remain unbuffered.
func parseCLIFlags(flags *flag.FlagSet, args []string, output, diagnostics io.Writer) error {
	var buffer bytes.Buffer
	flags.SetOutput(&buffer)
	flags.Usage = func() {
		_, _ = fmt.Fprintf(&buffer, "Usage: geoguard %s [flags]\n", flags.Name())
		flags.PrintDefaults()
	}
	err := flags.Parse(args)
	destination := diagnostics
	if errors.Is(err, flag.ErrHelp) {
		destination = output
	}
	if _, writeErr := io.Copy(destination, &buffer); writeErr != nil {
		return writeErr
	}
	return err
}
