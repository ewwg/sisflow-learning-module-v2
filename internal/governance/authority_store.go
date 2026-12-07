package governance

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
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
