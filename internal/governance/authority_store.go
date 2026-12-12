package governance

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// StartProcessWithAuthority loads all three published graph versions inside one
// transaction, resolves the actor from the Organization Graph, authorizes the
// start command, and pins all versions to the process instance.
func (s *GraphStore) StartProcessWithAuthority(ctx context.Context, workflowID string, workflowVersion int, organizationID string, organizationVersion int, policyID string, policyVersion int, participantID string, processContext map[string]any) (Process, error) {
	if s == nil || s.DB == nil {
		return Process{}, fmt.Errorf("governance database is not configured")
	}
	if participantID == "" {
		return Process{}, fmt.Errorf("server-resolved participant identity is required")
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return Process{}, err
	}
	defer tx.Rollback()
	workflowDoc, err := loadGraphTx(ctx, tx, GraphWorkflow, workflowID, workflowVersion, true, s)
	if err != nil {
		return Process{}, err
	}
	organizationDoc, err := loadGraphTx(ctx, tx, GraphOrganization, organizationID, organizationVersion, true, s)
	if err != nil {
		return Process{}, err
	}
	policyDoc, err := loadGraphTx(ctx, tx, GraphPolicy, policyID, policyVersion, true, s)
	if err != nil {
		return Process{}, err
	}
	var workflow WorkflowGraph
	if err = json.Unmarshal(workflowDoc.Definition, &workflow); err != nil {
		return Process{}, err
	}
	var organization OrganizationGraph
	if err = json.Unmarshal(organizationDoc.Definition, &organization); err != nil {
		return Process{}, err
	}
	var policy PolicyGraph
	if err = json.Unmarshal(policyDoc.Definition, &policy); err != nil {
		return Process{}, err
	}
	principal, err := (AuthorityEngine{}).ResolvePrincipal(organization, participantID, "workflow."+workflowID)
	if err != nil {
		return Process{}, fmt.Errorf("resolve process starter: %w", err)
	}
	decision := (PolicyEngine{}).Evaluate(policy, principal, "workflow.start", "workflow."+workflowID, map[string]any{"workflow_id": workflowID})
	if !decision.Allowed {
		return Process{}, fmt.Errorf("workflow start denied: %s", decision.Reason)
	}
	command, ok := s.Commands.Lookup("workflow.start")
	if !ok || command.ExecutionState != "runtime_control" {
		return Process{}, fmt.Errorf("workflow.start is not enabled")
	}
	if processContext == nil {
		processContext = map[string]any{}
	}
	ctxJSON, err := json.Marshal(processContext)
	if err != nil {
		return Process{}, err
	}
	var p Process
	err = tx.QueryRowContext(ctx, `INSERT INTO public.governance_process_instances(graph_type,graph_id,graph_version,organization_graph_id,organization_version,policy_graph_id,policy_version,current_node,status,context,created_by) VALUES('workflow',$1,$2,$3,$4,$5,$6,$7,'running',$8::jsonb,$9) RETURNING id::text,created_at,updated_at`, workflowID, workflowVersion, organizationID, organizationVersion, policyID, policyVersion, workflow.Entry, string(ctxJSON), participantID).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return Process{}, err
	}
	p.GraphType = GraphWorkflow
	p.GraphID = workflowID
	p.GraphVersion = workflowVersion
	p.OrganizationGraphID = organizationID
	p.OrganizationVersion = organizationVersion
	p.PolicyGraphID = policyID
	p.PolicyVersion = policyVersion
	p.CurrentNode = workflow.Entry
	p.Status = "running"
	p.Context = processContext
	p.CreatedBy = participantID
	metadata, _ := json.Marshal(map[string]any{"workflow_version": workflowVersion, "organization_graph_id": organizationID, "organization_version": organizationVersion, "policy_graph_id": policyID, "policy_version": policyVersion, "authorization_rule": decision.RuleID})
	if _, err = tx.ExecContext(ctx, `INSERT INTO public.governance_process_events(process_id,event_type,actor_id,to_node,metadata) VALUES($1::uuid,'process_started',$2,$3,$4::jsonb)`, p.ID, participantID, p.CurrentNode, string(metadata)); err != nil {
		return Process{}, err
	}
	if err = tx.Commit(); err != nil {
		return Process{}, err
	}
	return p, nil
}

// ReauthorizeProcessPolicy moves a running process to a newer published
// Policy Graph of the same identity. The actor is resolved against the process's
// pinned Organization Graph, and the NEW policy must explicitly authorize the
// reauthorization command. The process row update and audit event are atomic.
func (s *GraphStore) ReauthorizeProcessPolicy(ctx context.Context, processID, participantID, targetPolicyID string, targetPolicyVersion int, reason string) (Process, error) {
	if s == nil || s.DB == nil {
		return Process{}, fmt.Errorf("governance database is not configured")
	}
	if strings.TrimSpace(processID) == "" || strings.TrimSpace(participantID) == "" {
		return Process{}, fmt.Errorf("process and server-resolved participant identities are required")
	}
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return Process{}, fmt.Errorf("reauthorization reason is required")
	}
	command, ok := s.Commands.Lookup("process.policy.reauthorize")
	if !ok || command.ExecutionState != "runtime_control" {
		return Process{}, fmt.Errorf("process.policy.reauthorize is not enabled")
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return Process{}, err
	}
	defer tx.Rollback()

	var p Process
	var contextRaw []byte
	err = tx.QueryRowContext(ctx, `SELECT id::text,graph_type,graph_id,graph_version,COALESCE(organization_graph_id,''),COALESCE(organization_version,0),COALESCE(policy_graph_id,''),COALESCE(policy_version,0),current_node,status,context,created_by,created_at,updated_at FROM public.governance_process_instances WHERE id=$1::uuid FOR UPDATE`, processID).
		Scan(&p.ID, &p.GraphType, &p.GraphID, &p.GraphVersion, &p.OrganizationGraphID, &p.OrganizationVersion, &p.PolicyGraphID, &p.PolicyVersion, &p.CurrentNode, &p.Status, &contextRaw, &p.CreatedBy, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Process{}, ErrProcessNotFound
	}
	if err != nil {
		return Process{}, err
	}
	if p.GraphType != GraphWorkflow {
		return Process{}, fmt.Errorf("only workflow processes can be reauthorized")
	}
	if p.Status != "running" {
		return Process{}, fmt.Errorf("process is %s; only running processes can be reauthorized", p.Status)
	}
	if p.OrganizationGraphID == "" || p.PolicyGraphID == "" || p.OrganizationVersion < 1 || p.PolicyVersion < 1 {
		return Process{}, fmt.Errorf("process has no complete pinned authority graph versions")
	}
	if targetPolicyID != p.PolicyGraphID {
		return Process{}, fmt.Errorf("target Policy Graph must retain the process's pinned graph identity %q", p.PolicyGraphID)
	}
	if targetPolicyVersion <= p.PolicyVersion {
		return Process{}, fmt.Errorf("target Policy version must be newer than the pinned version %d", p.PolicyVersion)
	}
	if err = json.Unmarshal(contextRaw, &p.Context); err != nil {
		return Process{}, err
	}

	orgDoc, err := loadGraphTx(ctx, tx, GraphOrganization, p.OrganizationGraphID, p.OrganizationVersion, true, s)
	if err != nil {
		return Process{}, fmt.Errorf("load pinned Organization Graph: %w", err)
	}
	policyDoc, err := loadGraphTx(ctx, tx, GraphPolicy, targetPolicyID, targetPolicyVersion, true, s)
	if err != nil {
		return Process{}, fmt.Errorf("load target published Policy Graph: %w", err)
	}
	var organization OrganizationGraph
	if err = json.Unmarshal(orgDoc.Definition, &organization); err != nil {
		return Process{}, err
	}
	var policy PolicyGraph
	if err = json.Unmarshal(policyDoc.Definition, &policy); err != nil {
		return Process{}, err
	}
	resource := "workflow." + p.GraphID
	principal, err := (AuthorityEngine{}).ResolvePrincipal(organization, participantID, resource)
	if err != nil {
		return Process{}, fmt.Errorf("resolve reauthorization actor: %w", err)
	}
	attributes := map[string]any{
		"process_id": p.ID,
		"workflow_id": p.GraphID,
		"from_policy_graph_id": p.PolicyGraphID,
		"from_policy_version": p.PolicyVersion,
		"to_policy_graph_id": targetPolicyID,
		"to_policy_version": targetPolicyVersion,
		"reason": reason,
	}
	decision := (PolicyEngine{}).Evaluate(policy, principal, "process.policy.reauthorize", resource, attributes)
	if !decision.Allowed {
		return Process{}, fmt.Errorf("process policy reauthorization denied: %s", decision.Reason)
	}

	var transactionID string
	if err = tx.QueryRowContext(ctx, `SELECT txid_current()::text`).Scan(&transactionID); err != nil {
		return Process{}, fmt.Errorf("read reauthorization transaction id: %w", err)
	}
	metadata, err := json.Marshal(map[string]any{
		"transaction_id": transactionID,
		"from_policy_graph_id": p.PolicyGraphID,
		"from_policy_version": p.PolicyVersion,
		"to_policy_graph_id": targetPolicyID,
		"to_policy_version": targetPolicyVersion,
		"organization_graph_id": p.OrganizationGraphID,
		"organization_version": p.OrganizationVersion,
		"reason": reason,
		"authorization_rule": decision.RuleID,
	})
	if err != nil {
		return Process{}, err
	}
	// Write the immutable audit record first. The database pinning trigger
	// permits the narrowly-scoped Policy version update only when this matching
	// event already exists in the same transaction. Any later failure rolls
	// both writes back together.
	if _, err = tx.ExecContext(ctx, `INSERT INTO public.governance_process_events(process_id,event_type,actor_id,command,metadata) VALUES($1::uuid,'process_policy_reauthorized',$2,'process.policy.reauthorize',$3::jsonb)`, p.ID, participantID, string(metadata)); err != nil {
		return Process{}, fmt.Errorf("record process Policy reauthorization: %w", err)
	}
	if _, err = tx.ExecContext(ctx, `UPDATE public.governance_process_instances SET policy_graph_id=$2,policy_version=$3,updated_at=now() WHERE id=$1::uuid`, p.ID, targetPolicyID, targetPolicyVersion); err != nil {
		return Process{}, fmt.Errorf("update process Policy pin: %w", err)
	}
	if err = tx.Commit(); err != nil {
		return Process{}, err
	}
	p.PolicyGraphID = targetPolicyID
	p.PolicyVersion = targetPolicyVersion
	p.UpdatedAt = time.Now().UTC()
	return p, nil
}

// AdvanceProcessWithAuthority re-resolves the actor against the immutable
// Organization and Policy versions pinned when the process was started.
func (s *GraphStore) AdvanceProcessWithAuthority(ctx context.Context, processID, participantID, command string, contextPatch map[string]any) (Process, error) {
	p, err := s.GetProcess(ctx, processID)
	if err != nil {
		return Process{}, err
	}
	if p.OrganizationGraphID == "" || p.PolicyGraphID == "" {
		return Process{}, fmt.Errorf("process has no pinned authority graph versions; legacy process cannot be advanced through Authority Engine")
	}
	orgDoc, _, err := s.Get(ctx, GraphOrganization, p.OrganizationGraphID, p.OrganizationVersion)
	if err != nil {
		return Process{}, err
	}
	policyDoc, _, err := s.Get(ctx, GraphPolicy, p.PolicyGraphID, p.PolicyVersion)
	if err != nil {
		return Process{}, err
	}
	var org OrganizationGraph
	if err = json.Unmarshal(orgDoc.Definition, &org); err != nil {
		return Process{}, err
	}
	var policy PolicyGraph
	if err = json.Unmarshal(policyDoc.Definition, &policy); err != nil {
		return Process{}, err
	}
	resource := "workflow." + p.GraphID
	principal, err := (AuthorityEngine{}).ResolvePrincipal(org, participantID, resource)
	if err != nil {
		return Process{}, fmt.Errorf("resolve process actor: %w", err)
	}
	attributes := map[string]any{"process_id": processID, "workflow_id": p.GraphID}
	// Existing AdvanceProcess performs the row lock and atomic transition/event write.
	return s.AdvanceProcess(ctx, processID, command, principal, policy, resource, attributes, contextPatch)
}

// EnsureProcessExecutionStage moves a pinned process from assignment to
// execution exactly once. Repeated dispatch retries are idempotent when the
// process is already at execution.
func (s *GraphStore) EnsureProcessExecutionStage(ctx context.Context, processID string) error {
	process, err := s.GetProcess(ctx, processID)
	if err != nil {
		return err
	}
	if process.CurrentNode == "execution" {
		return nil
	}
	if process.CurrentNode != "assignment" {
		return fmt.Errorf("Governance Process %s must be at assignment or execution before dispatch (current=%q)", processID, process.CurrentNode)
	}
	if strings.TrimSpace(process.CreatedBy) == "" {
		return fmt.Errorf("Governance Process %s has no trusted creator for dispatch transition", processID)
	}
	_, err = s.AdvanceProcessWithAuthority(ctx, processID, process.CreatedBy, "workflow.advance", nil)
	if err != nil {
		// Another dispatch retry may have won the transition between the read
		// and update. Accept only the exact target node as an idempotent result.
		latest, readErr := s.GetProcess(ctx, processID)
		if readErr == nil && latest.Status == "running" && latest.CurrentNode == "execution" {
			return nil
		}
		return err
	}
	return nil
}

func loadGraphTx(ctx context.Context, tx *sql.Tx, kind GraphType, id string, version int, publishedOnly bool, s *GraphStore) (Document, error) {
	var raw []byte
	var status string
	query := `SELECT definition,status FROM public.governance_graph_definitions WHERE graph_type=$1 AND graph_id=$2 AND version=$3`
	if publishedOnly {
		query += ` AND status='published'`
	}
	err := tx.QueryRowContext(ctx, query, kind, id, version).Scan(&raw, &status)
	if errors.Is(err, sql.ErrNoRows) {
		return Document{}, ErrGraphNotFound
	}
	if err != nil {
		return Document{}, err
	}
	var doc Document
	if err = json.Unmarshal(raw, &doc); err != nil {
		return Document{}, err
	}
	if err = ValidateDocument(doc, s.Registry, s.Commands); err != nil {
		return Document{}, fmt.Errorf("stored %s graph is invalid: %w", kind, err)
	}
	return doc, nil
}
