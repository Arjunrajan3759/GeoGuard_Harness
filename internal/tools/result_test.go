package tools_test

import (
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/tools"
	"testing"
)

type mockCommand struct{ ID int }

func TestResultStatusAndCommandSafety(t *testing.T) {
	t.Parallel()
	failure := &gerr.Error{Code: gerr.WorkspaceViolation, Message: "target outside workspace; try an in-bounds target"}
	command := mockCommand{ID: 42}
	cases := []struct {
		name   string
		result tools.Result[mockCommand]
		status gerr.Status
		has    bool
	}{
		{"ok command", tools.OK(&command), gerr.StatusOK, true},
		{"ok read only", tools.OK[mockCommand](nil), gerr.StatusOK, false},
		{"error", tools.Failed[mockCommand](failure), gerr.StatusError, false},
		{"rejected", tools.Rejected[mockCommand](failure), gerr.StatusRejected, false},
		{"nil error", tools.Failed[mockCommand](nil), gerr.StatusError, false},
		{"nil rejection", tools.Rejected[mockCommand](nil), gerr.StatusRejected, false},
		{"zero", tools.Result[mockCommand]{}, gerr.StatusError, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if tc.result.Status() != tc.status || tools.HasCommand(tc.result) != tc.has || (tc.result.Command() != nil) != tc.has {
				t.Fatal("status/command invariant violated")
			}
			if tc.status != gerr.StatusOK && tc.name != "zero" && tc.result.Failure() == nil {
				t.Fatal("missing diagnostic")
			}
		})
	}
	result := tools.OK(&command)
	command.ID = 99
	copyCommand := result.Command()
	if copyCommand.ID != 42 {
		t.Fatal("input alias")
	}
	copyCommand.ID = 100
	if result.Command().ID != 42 {
		t.Fatal("output alias")
	}
	if tools.Failed[mockCommand](failure).Failure() != failure {
		t.Fatal("failure lost")
	}
}
