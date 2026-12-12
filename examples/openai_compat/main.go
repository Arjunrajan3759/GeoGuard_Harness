// Command openai_compat demonstrates in-process tools with Chat Completions.
package main

import (
	"context"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/agentloop"
	"os"
	"os/signal"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	err := agentloop.CLI(ctx, "openai", os.Args[1:], os.Stdout, os.Stderr)
	stop()
	if err != nil {
		if agentloop.PrintFailure(os.Stdout, err) != nil {
			os.Exit(1)
		}
		os.Exit(1)
	}
}
