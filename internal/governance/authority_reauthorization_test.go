package governance

import (
	"context"
	"encoding/json"
	"os"
	"regexp"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

func TestReauthorizeProcessPolicyIsTransactionalAndAudited(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	organization := OrganizationGraph{
		ContractVersion: ContractVersion,
		ID: "sisflow-organization",
		Version: 3,
		Participants: []Participant{{ID: "owner", Kind: "agent", DisplayName: "Owner", Status: "active"}},
		Roles: []Role{{ID: "owner", Name: "Owner", AuthorityLevel: 100}},
		RoleAssignments: []RoleAssignment{{ID: "owner-role", ParticipantID: "owner", RoleID: "owner", Status: "active"}},
	}
	policy := PolicyGraph{
		ContractVersion: ContractVersion,
		ID: "sisflow-ai-governance-policy",
		Version: 5,
		Rules: []PolicyRule{{
			ID: "owner-can-reauthorize-process-policy",
			SubjectRole: "owner",
			Command: "process.policy.reauthorize",
			Resource: "workflow.*",
			Effect: "allow",
			Priority: 100,
		}},
	}
	orgRaw, err := json.Marshal(Document{ContractVersion: ContractVersion, GraphType: GraphOrganization, ID: organization.ID, Version: organization.Version, Definition: mustJSONForTest(t, organization)})
	if err != nil {
		t.Fatal(err)
	}
	policyRaw, err := json.Marshal(Document{ContractVersion: ContractVersion, GraphType: GraphPolicy, ID: policy.ID, Version: policy.Version, Definition: mustJSONForTest(t, policy)})
	if err != nil {
		t.Fatal(err)
	}

	now := time.Now().UTC()
	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta("SELECT id::text,graph_type,graph_id,graph_version,COALESCE(organization_graph_id,''),COALESCE(organization_version,0),COALESCE(policy_graph_id,''),COALESCE(policy_version,0),current_node,status,context,created_by,created_at,updated_at FROM public.governance_process_instances WHERE id=$1::uuid FOR UPDATE")).
		WithArgs("process-1").
		WillReturnRows(sqlmock.NewRows([]string{"id","graph_type","graph_id","graph_version","organization_graph_id","organization_version","policy_graph_id","policy_version","current_node","status","context","created_by","created_at","updated_at"}).
			AddRow("process-1", "workflow", "management-assignment-lifecycle", 3, organization.ID, 3, policy.ID, 4, "order", "running", []byte(`{"purpose":"owner-governance-initiation-test"}`), "owner", now, now))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT definition,status FROM public.governance_graph_definitions WHERE graph_type=$1 AND graph_id=$2 AND version=$3 AND status='published'")).
		WithArgs(GraphOrganization, organization.ID, 3).
		WillReturnRows(sqlmock.NewRows([]string{"definition","status"}).AddRow(orgRaw, "published"))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT definition,status FROM public.governance_graph_definitions WHERE graph_type=$1 AND graph_id=$2 AND version=$3 AND status='published'")).
		WithArgs(GraphPolicy, policy.ID, 5).
		WillReturnRows(sqlmock.NewRows([]string{"definition","status"}).AddRow(policyRaw, "published"))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT txid_current()::text")).
		WillReturnRows(sqlmock.NewRows([]string{"txid_current"}).AddRow("123456"))
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO public.governance_process_events(process_id,event_type,actor_id,command,metadata) VALUES($1::uuid,'process_policy_reauthorized',$2,'process.policy.reauthorize',$3::jsonb)")).
		WithArgs("process-1", "owner", sqlmock.AnyArg()).WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec(regexp.QuoteMeta("UPDATE public.governance_process_instances SET policy_graph_id=$2,policy_version=$3,updated_at=now() WHERE id=$1::uuid")).
		WithArgs("process-1", policy.ID, 5).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	got, err := NewGraphStore(db).ReauthorizeProcessPolicy(context.Background(), "process-1", "owner", policy.ID, 5, "Owner approved Policy v5 migration")
	if err != nil {
		t.Fatalf("reauthorize process policy: %v", err)
	}
	if got.PolicyGraphID != policy.ID || got.PolicyVersion != 5 {
		t.Fatalf("policy pin = %s@v%d, want %s@v5", got.PolicyGraphID, got.PolicyVersion, policy.ID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestReauthorizationCommandIsRuntimeControl(t *testing.T) {
	command, ok := DefaultCommands().Lookup("process.policy.reauthorize")
	if !ok || command.ExecutionState != "runtime_control" {
		t.Fatalf("process policy reauthorization must be registered as runtime_control: %+v", command)
	}
}

func TestPolicyV5ExampleValidatesWithReauthorizationRule(t *testing.T) {
	raw, err := os.ReadFile("../../governance/examples/v1/policy-v5.example.json")
	if err != nil {
		t.Fatal(err)
	}
	var policy PolicyGraph
	if err := json.Unmarshal(raw, &policy); err != nil {
		t.Fatal(err)
	}
	if err := validatePolicy(policy, DefaultCommands()); err != nil {
		t.Fatalf("Policy v5 example is invalid: %v", err)
	}
	if policy.Version != 5 || len(policy.Rules) != 59 {
		t.Fatalf("Policy v5 identity/rule count = v%d/%d, want v5/59", policy.Version, len(policy.Rules))
	}
}
