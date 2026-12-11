package llmarm

import (
	"context"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/eval"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/sim"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/tools"
	"strings"
	"testing"
)

func TestToolPromptsUseSpecificDescriptions(t *testing.T) {
	t.Parallel()
	tasks, err := sim.Generate(context.Background(), 1, 0, .5)
	if err != nil {
		t.Fatal(err)
	}
	_, functions, err := prompt(context.Background(), eval.AgentTask{Scene: tasks[0]}, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(functions) != 3 {
		t.Fatal("missing tool definitions")
	}
	descriptions := tools.ToolDescriptions()
	for _, function := range functions {
		if function.Function.Description != descriptions[function.Function.Name] || !strings.Contains(function.Function.Description, "list_capabilities -> triangulate_object -> build_move_command") {
			t.Fatal("generic/mismatched adapter description")
		}
	}
}
