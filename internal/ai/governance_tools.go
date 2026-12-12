package ai

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/sisflow/learning-module/internal/governance"
)

// GovernanceRuntime exposes policy-checked Governance commands to the currently
// executing AI role. The actor is supplied by the server-side chat runtime;
// it is never accepted as a tool argument.
type GovernanceRuntime struct {
	Store     *governance.GraphStore
	Selection governance.GraphSelection
}

func NewGovernanceRuntime(db *sql.DB, selection governance.GraphSelection) *GovernanceRuntime {
	if db == nil {
		return nil
	}
	return &GovernanceRuntime{Store: governance.NewGraphStore(db), Selection: selection}
}

func (g *GovernanceRuntime) Tool() ToolDefinition {
	parameters, _ := json.Marshal(map[string]any{
		"type": "object",
		"additionalProperties": false,
		"properties": map[string]any{
			"operation": map[string]any{"type":"string","enum":[]string{"start_process","create_directive","create_assignment","assignment_action","advance_process","reauthorize_process_policy"}},
			"process_id": map[string]any{"type":"string"},
			"workflow_id": map[string]any{"type":"string"},
			"title": map[string]any{"type":"string"},
			"body": map[string]any{"type":"string"},
			"directive_id": map[string]any{"type":"string"},
			"assigned_to": map[string]any{"type":"string"},
			"instructions": map[string]any{"type":"string"},
			"execution": map[string]any{"type":"object","additionalProperties":false,"properties":map[string]any{
				"assignment_item_id":map[string]any{"type":"string"},
				"course_id":map[string]any{"type":"string"},
				"course_version":map[string]any{"type":"string"},
			}},
			"assignment_id": map[string]any{"type":"string"},
			"action": map[string]any{"type":"string","enum":[]string{"submit","block","clarification","approve","return","resolve_blocker","resolve_clarification"}},
			"payload": map[string]any{"type":"object"},
			"command": map[string]any{"type":"string"},
			"context": map[string]any{"type":"object"},
			"reason": map[string]any{"type":"string"},
		},
		"required": []string{"operation"},
	})
	return ToolDefinition{Type:"function", Function:ToolFunctionSchema{
		Name:"governance_execute",
		Description:"Выполнить одну команду SisFlow Governance от имени текущей AI-роли. Сервер сам задаёт actor по активной роли; не передавай actor_id, participant_id или role. Все полномочия проверяются по закреплённым Organization и Policy графам. Используй только для реального действия, а не для предположения о результате.",
		Parameters:parameters,
	}}
}

type governanceToolArgs struct {
	Operation   string                       `json:"operation"`
	ProcessID   string                       `json:"process_id,omitempty"`
	WorkflowID  string                       `json:"workflow_id,omitempty"`
	Title       string                       `json:"title,omitempty"`
	Body        string                       `json:"body,omitempty"`
	DirectiveID string                       `json:"directive_id,omitempty"`
	AssignedTo  string                       `json:"assigned_to,omitempty"`
	Instructions string                      `json:"instructions,omitempty"`
	Execution   *governance.ExecutionSpec    `json:"execution,omitempty"`
	AssignmentID string                      `json:"assignment_id,omitempty"`
	Action      string                       `json:"action,omitempty"`
	Payload     map[string]any               `json:"payload,omitempty"`
	Command     string                       `json:"command,omitempty"`
	Context     map[string]any               `json:"context,omitempty"`
	Reason      string                       `json:"reason,omitempty"`
}

// Execute binds the actor to the role that the server resolved for this chat.
// Policy evaluation in GraphStore remains authoritative for every operation.
func (g *GovernanceRuntime) Execute(ctx context.Context, role Role, raw string) (any, error) {
	if g == nil || g.Store == nil {
		return nil, fmt.Errorf("Governance runtime is not configured")
	}
	actor := governanceParticipantForRole(role)
	if actor == "" {
		return nil, fmt.Errorf("active AI role %q has no Governance participant mapping", role)
	}
	var args governanceToolArgs
	decoder := json.NewDecoder(bytes.NewBufferString(strings.TrimSpace(raw)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&args); err != nil {
		return nil, fmt.Errorf("invalid Governance command arguments: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("Governance command must contain one JSON object")
	}
	switch args.Operation {
	case "start_process":
		if err := g.Selection.Validate(); err != nil {
			return nil, fmt.Errorf("active Governance graph selection is invalid: %w", err)
		}
		if args.WorkflowID != "" && args.WorkflowID != g.Selection.Workflow.GraphID {
			return nil, fmt.Errorf("workflow_id must match the server-configured active Workflow")
		}
		process, err := g.Store.StartProcessWithAuthority(ctx,
			g.Selection.Workflow.GraphID, g.Selection.Workflow.Version,
			g.Selection.Organization.GraphID, g.Selection.Organization.Version,
			g.Selection.Policy.GraphID, g.Selection.Policy.Version, actor, args.Context)
		if err != nil { return nil, err }
		return map[string]any{"process":process,"actor_id":actor}, nil
	case "create_directive":
		if strings.TrimSpace(args.ProcessID)=="" || strings.TrimSpace(args.Title)=="" || strings.TrimSpace(args.Body)=="" {
			return nil, fmt.Errorf("process_id, title and body are required")
		}
		directive, err := g.Store.CreateDirective(ctx,args.ProcessID,actor,args.Title,args.Body)
		if err != nil { return nil,err }
		return map[string]any{"directive":directive,"actor_id":actor},nil
	case "create_assignment":
		if strings.TrimSpace(args.DirectiveID)=="" || strings.TrimSpace(args.AssignedTo)=="" || strings.TrimSpace(args.Title)=="" || strings.TrimSpace(args.Instructions)=="" {
			return nil, fmt.Errorf("directive_id, assigned_to, title and instructions are required")
		}
		assignment, err := g.Store.CreateAssignmentWithExecution(ctx,args.DirectiveID,actor,args.AssignedTo,args.Title,args.Instructions,args.Execution)
		if err != nil { return nil,err }
		return map[string]any{"assignment":assignment,"actor_id":actor},nil
	case "assignment_action":
		if strings.TrimSpace(args.AssignmentID)=="" || strings.TrimSpace(args.Action)=="" {
			return nil, fmt.Errorf("assignment_id and action are required")
		}
		assignment, err := g.Store.AssignmentAction(ctx,args.AssignmentID,actor,args.Action,args.Payload)
		if err != nil { return nil,err }
		return map[string]any{"assignment":assignment,"actor_id":actor},nil
	case "reauthorize_process_policy":
		if role != RoleOwner {
			return nil, fmt.Errorf("only the Owner role may request process Policy reauthorization")
		}
		if err := g.Selection.Validate(); err != nil {
			return nil, fmt.Errorf("active Governance graph selection is invalid: %w", err)
		}
		if strings.TrimSpace(args.ProcessID) == "" || strings.TrimSpace(args.Reason) == "" {
			return nil, fmt.Errorf("process_id and reason are required")
		}
		process, err := g.Store.ReauthorizeProcessPolicy(ctx, args.ProcessID, actor,
			g.Selection.Policy.GraphID, g.Selection.Policy.Version, args.Reason)
		if err != nil {
			return nil, err
		}
		return map[string]any{"process": process, "actor_id": actor, "reauthorized": true}, nil
	case "advance_process":
		if strings.TrimSpace(args.ProcessID)=="" || strings.TrimSpace(args.Command)=="" {
			return nil, fmt.Errorf("process_id and command are required")
		}
		process, err := g.Store.AdvanceProcessWithAuthority(ctx,args.ProcessID,actor,args.Command,args.Context)
		if err != nil { return nil,err }
		return map[string]any{"process":process,"actor_id":actor},nil
	default:
		return nil, fmt.Errorf("unsupported Governance operation %q", args.Operation)
	}
}

func governanceParticipantForRole(role Role) string {
	switch role {
	case RoleOwner, RoleCurator, RoleTrainer, RolePsychologist:
		return string(role)
	case Role("content_provider"):
		return "content-provider"
	default:
		return ""
	}
}
