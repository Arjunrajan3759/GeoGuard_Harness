package main

import (
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/testutil/agenttest"
	"testing"
)

func TestAgentLoop(t *testing.T) { agenttest.CheckFake(t, "anthropic") }
