package ai

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

//go:embed prompts/*.md
var embeddedPrompts embed.FS

// PromptStore loads editable Markdown prompts from an optional runtime
// directory, falling back to the versioned prompt files shipped with SisFlow.
type PromptStore struct {
	Dir string
}

func NewPromptStore(dir string) *PromptStore { return &PromptStore{Dir: strings.TrimSpace(dir)} }

func (s *PromptStore) Load(name string) (string, error) {
	name = filepath.Clean(strings.TrimSpace(name))
	if name == "." || strings.HasPrefix(name, "..") || filepath.IsAbs(name) {
		return "", fmt.Errorf("invalid AI prompt name %q", name)
	}
	if s != nil && s.Dir != "" {
		path := filepath.Join(s.Dir, name)
		if content, err := os.ReadFile(path); err == nil {
			if value := strings.TrimSpace(string(content)); value != "" {
				return value, nil
			}
			return "", fmt.Errorf("AI prompt %q is empty", name)
		} else if !os.IsNotExist(err) {
			return "", fmt.Errorf("read AI prompt %q: %w", path, err)
		}
	}
	content, err := fs.ReadFile(embeddedPrompts, filepath.ToSlash(filepath.Join("prompts", name)))
	if err != nil {
		return "", fmt.Errorf("AI prompt %q is unavailable: %w", name, err)
	}
	value := strings.TrimSpace(string(content))
	if value == "" {
		return "", fmt.Errorf("AI prompt %q is empty", name)
	}
	return value, nil
}

func (s *PromptStore) Role(role Role) (string, error) {
	switch role {
	case RoleCurator, RoleTrainer, RolePsychologist, RoleOwner, RoleContentProvider:
	default:
		role = RoleCurator
	}
	return s.Load(string(role) + ".md")
}
