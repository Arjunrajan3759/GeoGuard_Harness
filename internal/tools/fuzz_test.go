package tools

import (
	"context"
	"io"
	"math/rand/v2"
	"testing"

	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/audit"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
)

func TestThousandMutatedCallsNeverCommandOnFailure(t *testing.T) {
	t.Parallel()
	d, _, _ := dispatcher(t)
	// #nosec G404 -- Explicit seeded PCG for deterministic adversarial JSON mutations.
	rng := rand.New(rand.NewPCG(23, 24))
	for trial := 0; trial < 1000; trial++ {
		input := []byte(validMove)
		for range 1 + rng.IntN(5) {
			index := rng.IntN(len(input))
			input[index] = [8]byte{0, 1, 9, 34, 92, 127, 128, 255}[rng.IntN(8)]
		}
		response := d.Dispatch(context.Background(), "build_move_command", input)
		noCommandOnFailure(t, response)
	}
}
func FuzzDispatch(f *testing.F) {
	d, _, _ := dispatcher(f)
	logger, err := audit.New(io.Discard)
	if err != nil {
		f.Fatal(err)
	}
	d.logger = logger
	f.Add("build_move_command", []byte(validMove))
	f.Add("list_capabilities", []byte(`{}`))
	f.Add("triangulate_object", []byte(`{"observations":[]}`))
	f.Fuzz(func(t *testing.T, name string, input []byte) {
		response := d.Dispatch(context.Background(), name, input)
		noCommandOnFailure(t, response)
		if response.Status() == gerr.StatusOK && name != "build_move_command" && response.Command() != nil {
			t.Fatal("non-move tool carried a command")
		}
	})
}
