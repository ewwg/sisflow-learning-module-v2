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

var ErrDirectiveNotFound = errors.New("governance directive not found")
var ErrAssignmentNotFound = errors.New("governance assignment not found")

type Directive struct {
	ID        string    `json:"id"`
	ProcessID string    `json:"process_id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Status    string    `json:"status"`
	CreatedBy string    `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
}

type ExecutionSpec struct {
	AssignmentItemID string `json:"assignment_item_id"`
	CourseID         string `json:"course_id"`
	CourseVersion    string `json:"course_version"`
}

type Assignment struct {
	ID             string          `json:"id"`
	DirectiveID    string          `json:"directive_id"`
	ProcessID      string          `json:"process_id"`
	Title          string          `json:"title"`
	Instructions   string          `json:"instructions"`
	Execution      *ExecutionSpec  `json:"execution,omitempty"`
	AssignedTo     string          `json:"assigned_to"`
	Status         string          `json:"status"`
	Result         json.RawMessage `json:"result,omitempty"`
	ReviewComment  string          `json:"review_comment,omitempty"`
	CreatedBy      string          `json:"created_by"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
	AcknowledgedAt *time.Time      `json:"acknowledged_at,omitempty"`
	AcknowledgedBy string          `json:"acknowledged_by,omitempty"`
	AcceptedAt     *time.Time      `json:"accepted_at,omitempty"` // legacy read compatibility only
	SubmittedAt    *time.Time      `json:"submitted_at,omitempty"`
	CompletedAt    *time.Time      `json:"completed_at,omitempty"`
}

func (s *GraphStore) CreateDirective(ctx context.Context, processID, actorID, title, body string) (Directive, error) {
	if strings.TrimSpace(title) == "" || len(title) > 240 || strings.TrimSpace(body) == "" || len(body) > 20000 {
		return Directive{}, fmt.Errorf("directive title/body is required and must be within limits")
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return Directive{}, err
	}
	defer tx.Rollback()
	_, _, _, _, err = s.loadAuthorizedProcessTx(ctx, tx, processID, actorID, "directive.issue", "directive.*", map[string]any{"process_id": processID})
	if err != nil {
		return Directive{}, err
	}
	var d Directive
	err = tx.QueryRowContext(ctx, `INSERT INTO public.governance_directives(process_id,title,body,created_by) VALUES($1::uuid,$2,$3,$4) RETURNING id::text,process_id::text,title,body,status,created_by,created_at`, processID, strings.TrimSpace(title), strings.TrimSpace(body), actorID).Scan(&d.ID, &d.ProcessID, &d.Title, &d.Body, &d.Status, &d.CreatedBy, &d.CreatedAt)
	if err != nil {
		return Directive{}, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO public.governance_directive_events(directive_id,event_type,actor_id,payload) VALUES($1::uuid,'directive_issued',$2,jsonb_build_object('process_id',$3))`, d.ID, actorID, processID); err != nil {
		return Directive{}, err
	}
	if err = tx.Commit(); err != nil {
		return Directive{}, err
	}
	return d, nil
}

func (s *GraphStore) CreateAssignment(ctx context.Context, directiveID, actorID, assigneeID, title, instructions string) (Assignment, error) {
	return s.CreateAssignmentWithExecution(ctx, directiveID, actorID, assigneeID, title, instructions, nil)
}

func (s *GraphStore) CreateAssignmentWithExecution(ctx context.Context, directiveID, actorID, assigneeID, title, instructions string, execution *ExecutionSpec) (Assignment, error) {
	if strings.TrimSpace(title) == "" || len(title) > 240 || strings.TrimSpace(instructions) == "" || len(instructions) > 20000 || assigneeID == "" {
		return Assignment{}, fmt.Errorf("assignment title, instructions and assignee are required")
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return Assignment{}, err
	}
	defer tx.Rollback()
	var processID string
	if err = tx.QueryRowContext(ctx, `SELECT process_id::text FROM public.governance_directives WHERE id=$1::uuid AND status='issued'`, directiveID).Scan(&processID); errors.Is(err, sql.ErrNoRows) {
		return Assignment{}, ErrDirectiveNotFound
	} else if err != nil {
		return Assignment{}, err
	}
	process, org, _, _, err := s.loadAuthorizedProcessTx(ctx, tx, processID, actorID, "assignment.create", "assignment.*", map[string]any{"process_id": processID, "directive_id": directiveID, "assignee_id": assigneeID})
	if err != nil {
		return Assignment{}, err
	}
	workflowDoc, err := loadGraphTx(ctx, tx, GraphWorkflow, process.GraphID, process.GraphVersion, true, s)
	if err != nil {
		return Assignment{}, err
	}
	var assignmentWorkflow WorkflowGraph
	if err = json.Unmarshal(workflowDoc.Definition, &assignmentWorkflow); err != nil {
		return Assignment{}, err
	}
	initialTransition, err := NewWorkflowRuntime(s.Commands).Resolve(assignmentWorkflow, "assignment", "assignment.create", map[string]any{"process_id": processID, "directive_id": directiveID, "assignee_id": assigneeID})
	if err != nil {
		return Assignment{}, fmt.Errorf("assignment creation is not allowed by the pinned Workflow Graph: %w", err)
	}
	if initialTransition.To != "assigned" {
		return Assignment{}, fmt.Errorf("assignment creation must enter assigned state, graph resolved %q", initialTransition.To)
	}
	found := false
	for _, participant := range org.Participants {
		if participant.ID == assigneeID && participant.Status == "active" {
			found = true
			break
		}
	}
	if !found {
		return Assignment{}, fmt.Errorf("assignee %q is not an active organization participant", assigneeID)
	}
	if assigneeID == "sissy" && execution == nil {
		return Assignment{}, fmt.Errorf("execution specification is required for Sissy assignments")
	}
	if execution != nil {
		execution.CourseID = strings.TrimSpace(execution.CourseID)
		execution.CourseVersion = strings.TrimSpace(execution.CourseVersion)
		execution.AssignmentItemID = strings.TrimSpace(execution.AssignmentItemID)
		if execution.CourseID == "" || execution.CourseVersion == "" || execution.AssignmentItemID == "" {
			return Assignment{}, fmt.Errorf("execution.assignment_item_id, course_id and course_version are required")
		}
	}
	executionJSON, err := json.Marshal(execution)
	if err != nil {
		return Assignment{}, err
	}
	var a Assignment
	err = tx.QueryRowContext(ctx, `INSERT INTO public.governance_assignments(directive_id,process_id,title,instructions,assigned_to,created_by,execution_spec) VALUES($1::uuid,$2::uuid,$3,$4,$5,$6,$7::jsonb) RETURNING id::text,directive_id::text,process_id::text,title,instructions,assigned_to,status,created_by,created_at,updated_at`, directiveID, processID, strings.TrimSpace(title), strings.TrimSpace(instructions), assigneeID, actorID, string(executionJSON)).Scan(&a.ID, &a.DirectiveID, &a.ProcessID, &a.Title, &a.Instructions, &a.AssignedTo, &a.Status, &a.CreatedBy, &a.CreatedAt, &a.UpdatedAt)
	if execution != nil {
		a.Execution = execution
	}
	if err != nil {
		return Assignment{}, err
	}
	if err = s.assignmentEventTx(ctx, tx, a.ID, "assignment_created", actorID, map[string]any{"assigned_to": assigneeID}); err != nil {
		return Assignment{}, err
	}
	if err = tx.Commit(); err != nil {
		return Assignment{}, err
	}
	return a, nil
}

// AcknowledgeAssignment records that the assigned participant has seen the assignment.
// It deliberately does not change the assignment status.
func (s *GraphStore) AcknowledgeAssignment(ctx context.Context, assignmentID, actorID string) (Assignment, error) {
	if actorID == "" {
		return Assignment{}, fmt.Errorf("server-resolved actor is required")
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return Assignment{}, err
	}
	defer tx.Rollback()
	var a Assignment
	var acknowledgedAt sql.NullTime
	err = tx.QueryRowContext(ctx, `SELECT id::text,directive_id::text,process_id::text,title,instructions,assigned_to,status,created_by,created_at,updated_at,acknowledged_at,COALESCE(acknowledged_by,'') FROM public.governance_assignments WHERE id=$1::uuid FOR UPDATE`, assignmentID).Scan(&a.ID, &a.DirectiveID, &a.ProcessID, &a.Title, &a.Instructions, &a.AssignedTo, &a.Status, &a.CreatedBy, &a.CreatedAt, &a.UpdatedAt, &acknowledgedAt, &a.AcknowledgedBy)
	if errors.Is(err, sql.ErrNoRows) {
		return Assignment{}, ErrAssignmentNotFound
	}
	if err != nil {
		return Assignment{}, err
	}
	if actorID != a.AssignedTo {
		return Assignment{}, fmt.Errorf("only the assigned executor may acknowledge this assignment")
	}
	if a.Status != "assigned" && a.Status != "accepted" {
		return Assignment{}, fmt.Errorf("only an active assignment may be acknowledged")
	}
	_, _, _, _, err = s.loadAuthorizedProcessTx(ctx, tx, a.ProcessID, actorID, "assignment.acknowledge", "assignment."+a.ID, map[string]any{"assignment_id": a.ID, "process_id": a.ProcessID, "assigned_to": a.AssignedTo, "status": a.Status})
	if err != nil {
		return Assignment{}, err
	}
	if !acknowledgedAt.Valid {
		_, err = tx.ExecContext(ctx, `UPDATE public.governance_assignments SET acknowledged_at=now(),acknowledged_by=$2,updated_at=now() WHERE id=$1::uuid`, a.ID, actorID)
		if err != nil {
			return Assignment{}, err
		}
		if err = s.assignmentEventTx(ctx, tx, a.ID, "assignment_acknowledged", actorID, map[string]any{"status_unchanged": true}); err != nil {
			return Assignment{}, err
		}
	}
	if err = tx.Commit(); err != nil {
		return Assignment{}, err
	}
	return s.GetAssignment(ctx, a.ID)
}

// AssignmentAction is a closed state transition. Actor identity must come from the server.
func (s *GraphStore) AssignmentAction(ctx context.Context, assignmentID, actorID, action string, payload map[string]any) (Assignment, error) {
	if actorID == "" {
		return Assignment{}, fmt.Errorf("server-resolved actor is required")
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return Assignment{}, err
	}
	defer tx.Rollback()
	var a Assignment
	var result, executionRaw sql.NullString
	var acknowledgedAt, acceptedAt, submittedAt, completedAt sql.NullTime
	err = tx.QueryRowContext(ctx, `SELECT id::text,directive_id::text,process_id::text,title,instructions,assigned_to,status,result::text,COALESCE(review_comment,''),created_by,created_at,updated_at,acknowledged_at,COALESCE(acknowledged_by,''),accepted_at,submitted_at,completed_at,execution_spec::text FROM public.governance_assignments WHERE id=$1::uuid FOR UPDATE`, assignmentID).Scan(&a.ID, &a.DirectiveID, &a.ProcessID, &a.Title, &a.Instructions, &a.AssignedTo, &a.Status, &result, &a.ReviewComment, &a.CreatedBy, &a.CreatedAt, &a.UpdatedAt, &acknowledgedAt, &a.AcknowledgedBy, &acceptedAt, &submittedAt, &completedAt, &executionRaw)
	if errors.Is(err, sql.ErrNoRows) {
		return Assignment{}, ErrAssignmentNotFound
	}
	if err != nil {
		return Assignment{}, err
	}
	if result.Valid {
		a.Result = json.RawMessage(result.String)
	}
	if executionRaw.Valid && executionRaw.String != "null" && executionRaw.String != "{}" {
		var spec ExecutionSpec
		if err := json.Unmarshal([]byte(executionRaw.String), &spec); err != nil {
			return Assignment{}, err
		}
		a.Execution = &spec
	}
	if acknowledgedAt.Valid {
		t := acknowledgedAt.Time
		a.AcknowledgedAt = &t
	}
	if acceptedAt.Valid {
		t := acceptedAt.Time
		a.AcceptedAt = &t
	}
	if submittedAt.Valid {
		t := submittedAt.Time
		a.SubmittedAt = &t
	}
	if completedAt.Valid {
		t := completedAt.Time
		a.CompletedAt = &t
	}
	command, event, err := resolveAssignmentAction(action, a, actorID, payload)
	if err != nil {
		return Assignment{}, err
	}
	attrs := map[string]any{"assignment_id": a.ID, "process_id": a.ProcessID, "assigned_to": a.AssignedTo, "status": a.Status}
	process, _, _, _, authErr := s.loadAuthorizedProcessTx(ctx, tx, a.ProcessID, actorID, command, "assignment."+a.ID, attrs)
	if authErr != nil {
		return Assignment{}, authErr
	}
	workflowDoc, graphErr := loadGraphTx(ctx, tx, GraphWorkflow, process.GraphID, process.GraphVersion, true, s)
	if graphErr != nil {
		return Assignment{}, graphErr
	}
	var workflow WorkflowGraph
	if graphErr = json.Unmarshal(workflowDoc.Definition, &workflow); graphErr != nil {
		return Assignment{}, graphErr
	}
	currentNode := a.Status
	if currentNode == "accepted" {
		currentNode = "assigned"
	} // legacy rows only
	transitionContext := map[string]any{"assignment_id": a.ID, "process_id": a.ProcessID, "action": action}
	if action == "approve" || action == "return" {
		transitionContext["review_action"] = action
	}
	transition, graphErr := NewWorkflowRuntime(s.Commands).Resolve(workflow, currentNode, command, transitionContext)
	if graphErr != nil {
		return Assignment{}, fmt.Errorf("assignment transition rejected by pinned Workflow Graph: %w", graphErr)
	}
	next := transition.To
	var resultJSON any
	var comment string
	if payload != nil {
		if v, ok := payload["result"]; ok {
			resultJSON = v
		}
		if v, ok := payload["comment"].(string); ok {
			comment = v
		}
	}
	if action == "submit" {
		raw, e := json.Marshal(resultJSON)
		if e != nil {
			return Assignment{}, e
		}
		if resultJSON == nil {
			raw, e = json.Marshal(payload)
			if e != nil {
				return Assignment{}, e
			}
		}
		_, err = tx.ExecContext(ctx, `UPDATE public.governance_assignments SET status=$2,result=$3::jsonb,submitted_at=now(),updated_at=now() WHERE id=$1::uuid`, a.ID, next, string(raw))
	} else if action == "approve" || action == "return" {
		_, err = tx.ExecContext(ctx, `UPDATE public.governance_assignments SET status=$2,review_comment=$3,completed_at=CASE WHEN $2='completed' THEN now() ELSE NULL END,updated_at=now() WHERE id=$1::uuid`, a.ID, next, comment)
	} else {
		_, err = tx.ExecContext(ctx, `UPDATE public.governance_assignments SET status=$2,review_comment=NULLIF($3,''),updated_at=now() WHERE id=$1::uuid`, a.ID, next, comment)
	}
	if err != nil {
		return Assignment{}, err
	}
	if err = s.assignmentEventTx(ctx, tx, a.ID, event, actorID, payload); err != nil {
		return Assignment{}, err
	}
	dispatchStatus := ""
	switch action {
	case "block", "clarification":
		dispatchStatus = "waiting_resolution"
	case "resolve_blocker", "resolve_clarification", "return":
		dispatchStatus = "pending"
	case "submit":
		dispatchStatus = "awaiting_review"
	case "approve":
		dispatchStatus = "completed"
	}
	if dispatchStatus != "" {
		_, err = tx.ExecContext(ctx, `UPDATE public.governance_assignment_dispatch SET status=$2,available_at=CASE WHEN $2='pending' THEN now() ELSE available_at END,locked_until=NULL,last_error=NULL,updated_at=now() WHERE assignment_id=$1::uuid`, a.ID, dispatchStatus)
		if err != nil {
			return Assignment{}, err
		}
	}
	if err = tx.Commit(); err != nil {
		return Assignment{}, err
	}
	return s.GetAssignment(ctx, a.ID)
}

func (s *GraphStore) GetAssignment(ctx context.Context, id string) (Assignment, error) {
	var a Assignment
	var result, executionRaw sql.NullString
	var acknowledgedAt, acceptedAt, submittedAt, completedAt sql.NullTime
	err := s.DB.QueryRowContext(ctx, `SELECT id::text,directive_id::text,process_id::text,title,instructions,assigned_to,status,result::text,COALESCE(review_comment,''),created_by,created_at,updated_at,acknowledged_at,COALESCE(acknowledged_by,''),accepted_at,submitted_at,completed_at,execution_spec::text FROM public.governance_assignments WHERE id=$1::uuid`, id).Scan(&a.ID, &a.DirectiveID, &a.ProcessID, &a.Title, &a.Instructions, &a.AssignedTo, &a.Status, &result, &a.ReviewComment, &a.CreatedBy, &a.CreatedAt, &a.UpdatedAt, &acknowledgedAt, &a.AcknowledgedBy, &acceptedAt, &submittedAt, &completedAt, &executionRaw)
	if errors.Is(err, sql.ErrNoRows) {
		return Assignment{}, ErrAssignmentNotFound
	}
	if err != nil {
		return Assignment{}, err
	}
	if result.Valid {
		a.Result = json.RawMessage(result.String)
	}
	if executionRaw.Valid && executionRaw.String != "null" && executionRaw.String != "{}" {
		var spec ExecutionSpec
		if err := json.Unmarshal([]byte(executionRaw.String), &spec); err != nil {
			return Assignment{}, err
		}
		a.Execution = &spec
	}
	if acknowledgedAt.Valid {
		t := acknowledgedAt.Time
		a.AcknowledgedAt = &t
	}
	if acceptedAt.Valid {
		t := acceptedAt.Time
		a.AcceptedAt = &t
	}
	if submittedAt.Valid {
		t := submittedAt.Time
		a.SubmittedAt = &t
	}
	if completedAt.Valid {
		t := completedAt.Time
		a.CompletedAt = &t
	}
	return a, nil
}

func (s *GraphStore) loadAuthorizedProcessTx(ctx context.Context, tx *sql.Tx, processID, actorID, command, resource string, attrs map[string]any) (Process, OrganizationGraph, PolicyGraph, Principal, error) {
	var p Process
	var ctxRaw []byte
	err := tx.QueryRowContext(ctx, `SELECT id::text,graph_type,graph_id,graph_version,COALESCE(organization_graph_id,''),COALESCE(organization_version,0),COALESCE(policy_graph_id,''),COALESCE(policy_version,0),current_node,status,context,created_by,created_at,updated_at FROM public.governance_process_instances WHERE id=$1::uuid FOR SHARE`, processID).Scan(&p.ID, &p.GraphType, &p.GraphID, &p.GraphVersion, &p.OrganizationGraphID, &p.OrganizationVersion, &p.PolicyGraphID, &p.PolicyVersion, &p.CurrentNode, &p.Status, &ctxRaw, &p.CreatedBy, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return p, OrganizationGraph{}, PolicyGraph{}, Principal{}, ErrProcessNotFound
	}
	if err != nil {
		return p, OrganizationGraph{}, PolicyGraph{}, Principal{}, err
	}
	if p.Status != "running" {
		return p, OrganizationGraph{}, PolicyGraph{}, Principal{}, fmt.Errorf("governance process is %s", p.Status)
	}
	var orgRaw, policyRaw []byte
	err = tx.QueryRowContext(ctx, `SELECT definition FROM public.governance_graph_definitions WHERE graph_type='organization' AND graph_id=$1 AND version=$2`, p.OrganizationGraphID, p.OrganizationVersion).Scan(&orgRaw)
	if err != nil {
		return p, OrganizationGraph{}, PolicyGraph{}, Principal{}, err
	}
	err = tx.QueryRowContext(ctx, `SELECT definition FROM public.governance_graph_definitions WHERE graph_type='policy' AND graph_id=$1 AND version=$2`, p.PolicyGraphID, p.PolicyVersion).Scan(&policyRaw)
	if err != nil {
		return p, OrganizationGraph{}, PolicyGraph{}, Principal{}, err
	}
	var od, pd Document
	if err = json.Unmarshal(orgRaw, &od); err != nil {
		return p, OrganizationGraph{}, PolicyGraph{}, Principal{}, err
	}
	if err = json.Unmarshal(policyRaw, &pd); err != nil {
		return p, OrganizationGraph{}, PolicyGraph{}, Principal{}, err
	}
	if err = ValidateDocument(od, s.Registry, s.Commands); err != nil {
		return p, OrganizationGraph{}, PolicyGraph{}, Principal{}, fmt.Errorf("pinned organization graph is invalid: %w", err)
	}
	if err = ValidateDocument(pd, s.Registry, s.Commands); err != nil {
		return p, OrganizationGraph{}, PolicyGraph{}, Principal{}, fmt.Errorf("pinned policy graph is invalid: %w", err)
	}
	var org OrganizationGraph
	var policy PolicyGraph
	if err = json.Unmarshal(od.Definition, &org); err != nil {
		return p, org, policy, Principal{}, err
	}
	if err = json.Unmarshal(pd.Definition, &policy); err != nil {
		return p, org, policy, Principal{}, err
	}
	principal, err := (AuthorityEngine{}).ResolvePrincipal(org, actorID, resource)
	if err != nil {
		return p, org, policy, Principal{}, err
	}
	decision := (PolicyEngine{}).Evaluate(policy, principal, command, resource, attrs)
	if !decision.Allowed {
		return p, org, policy, principal, fmt.Errorf("%s denied: %s", command, decision.Reason)
	}
	return p, org, policy, principal, nil
}

func (s *GraphStore) assignmentEventTx(ctx context.Context, tx *sql.Tx, id, event, actor string, payload map[string]any) error {
	if payload == nil {
		payload = map[string]any{}
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO public.governance_assignment_events(assignment_id,event_type,actor_id,payload) VALUES($1::uuid,$2,$3,$4::jsonb)`, id, event, actor, string(raw))
	return err
}

func resolveAssignmentAction(action string, a Assignment, actorID string, payload map[string]any) (command, event string, err error) {
	switch action {
	case "block":
		command, event = "assignment.report_blocked", "assignment_blocked"
		if actorID != a.AssignedTo {
			err = fmt.Errorf("only the assigned executor may report a blockage")
		}
	case "clarification":
		command, event = "assignment.request_clarification", "clarification_requested"
		if actorID != a.AssignedTo {
			err = fmt.Errorf("only the assigned executor may request clarification")
		}
	case "resolve_blocker":
		command, event = "assignment.resolve_blocker", "assignment_unblocked"
	case "resolve_clarification":
		command, event = "assignment.resolve_clarification", "assignment_clarification_resolved"
	case "submit":
		command, event = "assignment.submit_result", "result_submitted"
		if actorID != a.AssignedTo {
			err = fmt.Errorf("only the assigned executor may submit a result")
		}
		if len(payload) == 0 {
			err = fmt.Errorf("result payload is required")
		}
	case "approve":
		command, event = "assignment.review_result", "result_accepted"
	case "return":
		command, event = "assignment.review_result", "result_returned"
		comment, _ := payload["comment"].(string)
		if strings.TrimSpace(comment) == "" {
			err = fmt.Errorf("a review comment is required when returning a result")
		}
	default:
		err = fmt.Errorf("unsupported assignment action %q", action)
	}
	return
}
