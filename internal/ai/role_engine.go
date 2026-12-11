package ai

import "strings"

// Role is the active operating identity of the shared AI core.
type Role string

const (
	RoleCurator      Role = "curator"
	RoleTrainer      Role = "trainer"
	RolePsychologist Role = "psychologist"
	RoleOwner        Role = "owner"
	RoleContentProvider Role = "content_provider"
)

// RoleContext contains server-resolved identity and authority metadata.
// Behavioural instructions are loaded separately by PromptStore.
type RoleContext struct {
	ID        Role   `json:"id"`
	Title     string `json:"title"`
	Authority string `json:"authority"`
}

type RoleEngine struct{}

func NewRoleEngine() *RoleEngine { return &RoleEngine{} }

func (e *RoleEngine) Resolve(requested, current string) RoleContext {
	candidate := strings.ToLower(strings.TrimSpace(requested))
	if candidate == "" {
		candidate = strings.ToLower(strings.TrimSpace(current))
	}
	switch Role(candidate) {
	case RoleTrainer:
		return RoleContext{ID: RoleTrainer, Title: "Тренер", Authority: "role"}
	case RolePsychologist:
		return RoleContext{ID: RolePsychologist, Title: "Психолог", Authority: "role"}
	case RoleOwner:
		return RoleContext{ID: RoleOwner, Title: "Владелец", Authority: "superuser"}
	case RoleContentProvider:
		return RoleContext{ID: RoleContentProvider, Title: "Поставщик контента", Authority: "role"}
	default:
		return RoleContext{ID: RoleCurator, Title: "Куратор", Authority: "role"}
	}
}

func (e *RoleEngine) Valid(role string) bool {
	switch Role(strings.ToLower(strings.TrimSpace(role))) {
	case RoleCurator, RoleTrainer, RolePsychologist, RoleOwner, RoleContentProvider:
		return true
	default:
		return false
	}
}
