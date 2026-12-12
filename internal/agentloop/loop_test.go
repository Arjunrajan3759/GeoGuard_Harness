package agentloop_test

import (
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/testutil/agenttest"
	"testing"
)

func TestFakeProviders(t *testing.T) {
	for _, api := range []string{"openai", "anthropic"} {
		t.Run(api, func(t *testing.T) { agenttest.CheckFake(t, api) })
	}
}
