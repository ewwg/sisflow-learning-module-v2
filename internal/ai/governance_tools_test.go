package ai

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/sisflow/learning-module/internal/governance"
)

func TestGovernanceToolDoesNotAcceptClientActorIdentity(t *testing.T) {
	tool := (&GovernanceRuntime{}).Tool()
	if tool.Function.Name != "governance_execute" {
		t.Fatalf("tool name=%q", tool.Function.Name)
	}
	var schema map[string]any
	if err := json.Unmarshal(tool.Function.Parameters, &schema); err != nil {
		t.Fatal(err)
	}
	if schema["additionalProperties"] != false {
		t.Fatalf("Governance tool must reject unknown fields: %#v", schema)
	}
	properties, ok := schema["properties"].(map[string]any)
	if !ok {
		t.Fatalf("missing tool properties: %#v", schema)
	}
	for _, forbidden := range []string{"actor_id", "participant_id", "role", "user_id"} {
		if _, exists := properties[forbidden]; exists {
			t.Errorf("client-controlled identity field %q must not be exposed", forbidden)
		}
	}
	if !strings.Contains(tool.Function.Description, "текущей AI-роли") {
		t.Fatalf("tool description does not bind actor to active role: %s", tool.Function.Description)
	}
}

func TestGovernanceRoleMapping(t *testing.T) {
	cases := map[Role]string{
		RoleOwner: "owner",
		RoleCurator: "curator",
		RoleTrainer: "trainer",
		RolePsychologist: "psychologist",
		RoleContentProvider: "content-provider",
	}
	for role, want := range cases {
		if got := governanceParticipantForRole(role); got != want {
			t.Errorf("role %q maps to %q, want %q", role, got, want)
		}
	}
	if got := governanceParticipantForRole(Role("unknown")); got != "" {
		t.Fatalf("unknown role mapped to %q", got)
	}
}

func TestGovernanceToolExposesOwnerPolicyReauthorizationWithoutVersionOverride(t *testing.T) {
	tool := (&GovernanceRuntime{}).Tool()
	var schema map[string]any
	if err := json.Unmarshal(tool.Function.Parameters, &schema); err != nil {
		t.Fatal(err)
	}
	properties := schema["properties"].(map[string]any)
	operation := properties["operation"].(map[string]any)
	enum := operation["enum"].([]any)
	found := false
	for _, item := range enum {
		if item == "reauthorize_process_policy" {
			found = true
		}
	}
	if !found {
		t.Fatal("reauthorize_process_policy operation is not exposed")
	}
	if _, ok := properties["reason"]; !ok {
		t.Fatal("reauthorization reason must be required as an available argument")
	}
	if _, ok := properties["target_policy_version"]; ok {
		t.Fatal("AI model must not choose the target Policy version; it comes from active server selection")
	}
}

func TestOnlyOwnerRoleCanRequestProcessPolicyReauthorization(t *testing.T) {
	runtime := &GovernanceRuntime{Store: governance.NewGraphStore(nil)}
	_, err := runtime.Execute(context.Background(), RoleCurator, `{"operation":"reauthorize_process_policy","process_id":"p","reason":"test"}`)
	if err == nil || !strings.Contains(err.Error(), "only the Owner role") {
		t.Fatalf("non-Owner role must be rejected before attempting DB access, got %v", err)
	}
}
