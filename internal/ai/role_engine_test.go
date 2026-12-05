package ai

import (
	"strings"
	"testing"
)

func TestRoleEngineResolvesAllRolesAndOwnerSuperuser(t *testing.T) {
	engine := NewRoleEngine()
	cases := []struct {
		input string
		want  Role
	}{
		{"curator", RoleCurator}, {"trainer", RoleTrainer}, {"psychologist", RolePsychologist}, {"owner", RoleOwner}, {"unknown", RoleCurator},
	}
	for _, tc := range cases {
		got := engine.Resolve(tc.input, "")
		if got.ID != tc.want {
			t.Fatalf("Resolve(%q)=%q want %q", tc.input, got.ID, tc.want)
		}
	}
	owner := engine.Resolve("owner", "")
	if owner.Authority != "superuser" {
		t.Fatalf("owner authority=%q", owner.Authority)
	}
	if !strings.Contains(owner.Instruction, "не изменение БД") {
		t.Fatalf("owner instruction lacks action boundary: %s", owner.Instruction)
	}
}

func TestRoleEngineKeepsCurrentRoleWhenNoNewRoleRequested(t *testing.T) {
	got := NewRoleEngine().Resolve("", "trainer")
	if got.ID != RoleTrainer {
		t.Fatalf("got role %q", got.ID)
	}
}
