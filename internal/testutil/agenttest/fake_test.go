package agenttest

import "testing"

func TestFixtures(t *testing.T) {
	for _, api := range []string{"openai", "anthropic"} {
		t.Run(api, func(t *testing.T) { CheckFake(t, api) })
	}
}
