package governance

import (
	"database/sql"
	"fmt"
	"os"
	"strings"
	"testing"

	_ "github.com/lib/pq"
)

// This test exercises the real PostgreSQL trigger and event CHECK constraint.
// Set SISFLOW_TEST_DATABASE_URL to a disposable database with all migrations
// applied. Every fixture is rolled back.
func TestPostgresPolicyReauthorizationRequiresMatchingAuditEvent(t *testing.T) {
	dsn := strings.TrimSpace(os.Getenv("SISFLOW_TEST_DATABASE_URL"))
	if dsn == "" {
		t.Skip("SISFLOW_TEST_DATABASE_URL is not set")
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		t.Fatal(err)
	}

	t.Run("bare Policy pin update is rejected", func(t *testing.T) {
		tx, err := db.Begin()
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback()
		fixture := insertReauthorizationFixture(t, tx)
		_, err = tx.Exec(
			`UPDATE public.governance_process_instances
			 SET policy_version=$2, updated_at=now() WHERE id=$1::uuid`,
			fixture.processID, fixture.newPolicyVersion,
		)
		if err == nil || !strings.Contains(err.Error(), "matching process_policy_reauthorized audit event") {
			t.Fatalf("bare Policy pin update error = %v, want matching-audit-event rejection", err)
		}
	})

	t.Run("matching audit event permits forward Policy pin update", func(t *testing.T) {
		tx, err := db.Begin()
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback()
		fixture := insertReauthorizationFixture(t, tx)
		var transactionID string
		if err := tx.QueryRow(`SELECT txid_current()::text`).Scan(&transactionID); err != nil {
			t.Fatal(err)
		}
		metadata := fmt.Sprintf(
			`{"transaction_id":%q,"from_policy_graph_id":%q,"from_policy_version":%d,"to_policy_graph_id":%q,"to_policy_version":%d,"organization_graph_id":%q,"organization_version":%d,"reason":"integration test","authorization_rule":"owner-can-reauthorize-process-policy"}`, transactionID,
			fixture.policyID, fixture.oldPolicyVersion,
			fixture.policyID, fixture.newPolicyVersion,
			fixture.organizationID, fixture.organizationVersion,
		)
		if _, err := tx.Exec(
			`INSERT INTO public.governance_process_events
			 (process_id,event_type,actor_id,command,metadata)
			 VALUES($1::uuid,'process_policy_reauthorized','owner','process.policy.reauthorize',$2::jsonb)`,
			fixture.processID, metadata,
		); err != nil {
			t.Fatalf("insert reauthorization audit event: %v", err)
		}
		if _, err := tx.Exec(
			`UPDATE public.governance_process_instances
			 SET policy_version=$2, updated_at=now() WHERE id=$1::uuid`,
			fixture.processID, fixture.newPolicyVersion,
		); err != nil {
			t.Fatalf("audited Policy pin update: %v", err)
		}
		var got int
		if err := tx.QueryRow(
			`SELECT policy_version FROM public.governance_process_instances WHERE id=$1::uuid`,
			fixture.processID,
		).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != fixture.newPolicyVersion {
			t.Fatalf("policy_version = %d, want %d", got, fixture.newPolicyVersion)
		}
	})
}

type reauthorizationFixture struct {
	processID           string
	policyID            string
	oldPolicyVersion    int
	newPolicyVersion    int
	organizationID      string
	organizationVersion int
}

func insertReauthorizationFixture(t *testing.T, tx *sql.Tx) reauthorizationFixture {
	t.Helper()
	var f reauthorizationFixture
	err := tx.QueryRow(`
		WITH wf AS (
			SELECT graph_id, version
			FROM public.governance_graph_definitions
			WHERE graph_type='workflow' AND status='published'
			ORDER BY version DESC LIMIT 1
		),
		org AS (
			SELECT graph_id, version
			FROM public.governance_graph_definitions
			WHERE graph_type='organization' AND status='published'
			ORDER BY version DESC LIMIT 1
		),
		pol AS (
			SELECT p1.graph_id, p1.version AS old_version, p2.version AS new_version
			FROM public.governance_graph_definitions p1
			JOIN public.governance_graph_definitions p2
			  ON p2.graph_type='policy'
			 AND p2.graph_id=p1.graph_id
			 AND p2.status='published'
			 AND p2.version>p1.version
			WHERE p1.graph_type='policy' AND p1.status='published'
			ORDER BY p1.version DESC
			LIMIT 1
		)
		INSERT INTO public.governance_process_instances
			(graph_type,graph_id,graph_version,
			 organization_graph_id,organization_version,
			 policy_graph_id,policy_version,current_node,status,context,created_by)
		SELECT 'workflow',wf.graph_id,wf.version,
		       org.graph_id,org.version,
		       pol.graph_id,pol.old_version,'order','running','{}'::jsonb,'integration-test'
		FROM wf CROSS JOIN org CROSS JOIN pol
		RETURNING id::text, policy_graph_id, policy_version,
		          organization_graph_id, organization_version
	`).Scan(&f.processID, &f.policyID, &f.oldPolicyVersion, &f.organizationID, &f.organizationVersion)
	if err != nil {
		t.Fatalf("insert integration process fixture (requires published Workflow, Organization and two published versions of one Policy): %v", err)
	}
	var next int
	err = tx.QueryRow(
		`SELECT version FROM public.governance_graph_definitions
		 WHERE graph_type='policy' AND graph_id=$1 AND status='published' AND version>$2
		 ORDER BY version LIMIT 1`,
		f.policyID, f.oldPolicyVersion,
	).Scan(&next)
	if err != nil {
		t.Fatalf("find newer published Policy version: %v", err)
	}
	f.newPolicyVersion = next
	return f
}
