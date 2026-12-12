package config

import "testing"

func TestDefaultGovernanceSelectionUsesOwnerPolicyV5(t *testing.T) {
	selection := Default().Governance

	if selection.Organization.GraphID != "sisflow-organization" || selection.Organization.Version != 3 {
		t.Fatalf("Organization selection = %s@v%d, want sisflow-organization@v3",
			selection.Organization.GraphID, selection.Organization.Version)
	}
	if selection.Policy.GraphID != "sisflow-ai-governance-policy" || selection.Policy.Version != 5 {
		t.Fatalf("Policy selection = %s@v%d, want sisflow-ai-governance-policy@v5",
			selection.Policy.GraphID, selection.Policy.Version)
	}
	if selection.Workflow.GraphID != "management-assignment-lifecycle" || selection.Workflow.Version != 3 {
		t.Fatalf("Workflow selection = %s@v%d, want management-assignment-lifecycle@v3",
			selection.Workflow.GraphID, selection.Workflow.Version)
	}
}
