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
		{"curator", RoleCurator}, {"trainer", RoleTrainer}, {"psychologist", RolePsychologist}, {"owner", RoleOwner}, {"content_provider", RoleContentProvider}, {"unknown", RoleCurator},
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
	ownerPrompt, err := NewPromptStore("").Role(RoleOwner)
	if err != nil {
		t.Fatalf("load Owner prompt: %v", err)
	}
	if !strings.Contains(ownerPrompt, "Не заявляй") {
		t.Fatalf("Owner prompt lacks action boundary: %s", ownerPrompt)
	}
}

func TestRoleEngineKeepsCurrentRoleWhenNoNewRoleRequested(t *testing.T) {
	got := NewRoleEngine().Resolve("", "trainer")
	if got.ID != RoleTrainer {
		t.Fatalf("got role %q", got.ID)
	}
}

func TestTrainerPromptDefinesLongitudinalTeachingBehavior(t *testing.T) {
	trainerPrompt, err := NewPromptStore("").Role(RoleTrainer)
	if err != nil {
		t.Fatalf("load Trainer prompt: %v", err)
	}
	for _, required := range []string{
		"Непрерывность обучения",
		"Не считай один правильный ответ доказательством освоения навыка",
		"Если прежний подход не помог, измени его",
		"Не выдумывай названия существующих курсов",
	} {
		if !strings.Contains(trainerPrompt, required) {
			t.Errorf("Trainer prompt missing %q", required)
		}
	}
}

func TestContentProviderRoleUsesDedicatedPromptAndGovernanceIdentity(t *testing.T) {
	role := NewRoleEngine().Resolve("content_provider", "")
	if role.ID != RoleContentProvider {
		t.Fatalf("role=%q", role.ID)
	}
	prompt, err := NewPromptStore("").Role(RoleContentProvider)
	if err != nil {
		t.Fatalf("load Content Provider prompt: %v", err)
	}
	if !strings.Contains(prompt, "Content Provider") {
		t.Fatalf("unexpected prompt: %s", prompt)
	}
	if got := governanceParticipantForRole(RoleContentProvider); got != "content-provider" {
		t.Fatalf("Governance participant=%q", got)
	}
}
