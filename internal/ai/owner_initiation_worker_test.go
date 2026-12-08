package ai

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseOwnerInitiationDecision(t *testing.T) {
	got, err := parseOwnerInitiationDecision("{\"decision\":\"initiate\",\"reason\":\"Есть незавершённый вопрос\",\"topic\":\"Продолжение плана\"}")
	if err != nil {
		t.Fatal(err)
	}
	if got.Decision != "initiate" || got.Topic == "" {
		t.Fatalf("unexpected decision: %+v", got)
	}
	if _, err := parseOwnerInitiationDecision("{\"decision\":\"initiate\",\"reason\":\"нет темы\"}"); err == nil {
		t.Fatal("expected initiate decision without topic to fail")
	}
	if _, err := parseOwnerInitiationDecision("{\"decision\":\"delete_database\"}"); err == nil {
		t.Fatal("expected unknown decision to fail")
	}
}

func TestPromptStoreLoadsExternalOverride(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "owner.md"), []byte("external owner prompt"), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := NewPromptStore(dir).Role(RoleOwner)
	if err != nil {
		t.Fatal(err)
	}
	if got != "external owner prompt" {
		t.Fatalf("got %q", got)
	}
}

func TestPromptStoreHasEmbeddedOwnerInitiationPrompts(t *testing.T) {
	store := NewPromptStore("")
	decision, err := store.Load("owner_initiation_decision.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(decision, "no_action") {
		t.Fatalf("decision prompt lacks no_action option: %s", decision)
	}
	opening, err := store.Load("owner_initiation_opening.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(opening, "самостоятельно начинаешь разговор") {
		t.Fatalf("opening prompt lacks autonomous-initiation wording: %s", opening)
	}
}
