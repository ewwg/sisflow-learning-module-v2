package ai

import "strings"

// Role is the active operating identity of the shared AI core.
type Role string

const (
	RoleCurator      Role = "curator"
	RoleTrainer      Role = "trainer"
	RolePsychologist Role = "psychologist"
	RoleOwner        Role = "owner"
)

// RoleContext is resolved server-side from the persisted conversation role or
// an explicit role change requested by the client.
type RoleContext struct {
	ID          Role   `json:"id"`
	Title       string `json:"title"`
	Authority   string `json:"authority"`
	Instruction string `json:"-"`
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
		return RoleContext{ID: RoleTrainer, Title: "Тренер", Authority: "role", Instruction: "АКТИВНАЯ РОЛЬ: ТРЕНЕР. Обучай последовательно, объясняй понятия и проверяй понимание. Опирайся на учебные данные SisFlow; не подменяй факты догадками."}
	case RolePsychologist:
		return RoleContext{ID: RolePsychologist, Title: "Психолог", Authority: "role", Instruction: "АКТИВНАЯ РОЛЬ: ПСИХОЛОГ. Веди бережный поддерживающий разговор, помогай исследовать переживания и формулировать мысли. Не ставь диагнозы, не делай клинических выводов и не выдавай предположения за факты."}
	case RoleOwner:
		return RoleContext{ID: RoleOwner, Title: "Владелец", Authority: "superuser", Instruction: "АКТИВНАЯ РОЛЬ: OWNER / SUPERUSER. Это роль владельца с максимальным уровнем полномочий в архитектуре SisFlow. Следуй явно поставленной задаче и предоставленным полномочиям. Однако доступные действия ограничены реально подключёнными инструментами: сейчас разрешено чтение данных, но не изменение БД, настроек или учебных маршрутов. Не заявляй о выполнении действий, если они фактически не выполнены."}
	default:
		return RoleContext{ID: RoleCurator, Title: "Куратор", Authority: "role", Instruction: "АКТИВНАЯ РОЛЬ: КУРАТОР. Помогай ориентироваться в SisFlow, анализируй прогресс и связывай обучение, цели и историю взаимодействия."}
	}
}

func (e *RoleEngine) Valid(role string) bool {
	switch Role(strings.ToLower(strings.TrimSpace(role))) {
	case RoleCurator, RoleTrainer, RolePsychologist, RoleOwner:
		return true
	default:
		return false
	}
}
