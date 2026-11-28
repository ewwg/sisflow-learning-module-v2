package config

import (
	"encoding/json"
	"fmt"
	"os"

	learningruntime "github.com/sisflow/learning-module/learning/runtime"
	"github.com/sisflow/learning-module/notifications"
)

// //////////
type AdminDocFolder struct {
	Path  string `json:"path"`
	Group string `json:"group"`
}

type AdminDocFile struct {
	Path        string `json:"path"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Group       string `json:"group"`
}

type AdminDocGroup struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Order int    `json:"order"`
}

type AdminDocsConfig struct {
	Groups  []AdminDocGroup  `json:"groups"`
	Folders []AdminDocFolder `json:"folders"`
	Files   []AdminDocFile   `json:"files"`
}

// ////
type Config struct {
	Addr         string `json:"addr"`
	DatabaseURL  string `json:"database_url"`
	ExtractedDir string `json:"extracted_dir"`

	CoursesDir     string `json:"courses_dir"`
	CoursesIndex   string `json:"courses_index"`
	RegistryPath   string `json:"registry"`
	Glossary       string `json:"glossary"`
	ConceptIndex   string `json:"concept_index"`
	CourseTemplate string `json:"course_template"`

	ScreensDir   string `json:"screens_dir"`
	ContentDir   string `json:"content_dir"`
	ExercisesDir string `json:"exercises_dir"`
	StaticDir    string `json:"static_dir"`

	AdminDocs     AdminDocsConfig      `json:"admin_docs"`
	Notifications notifications.Config `json:"notifications"`

	Registry learningruntime.Registry         `json:"-"`
	Index    *learningruntime.CourseIndex     `json:"-"`
	Store    *learningruntime.FileCourseStore `json:"-"`
}

func Default() Config {
	return Config{
		Addr:           ":8080",
		RegistryPath:   "./learning/registry.json",
		CoursesIndex:   "./learning/courses.index.json",
		CoursesDir:     "./learning/courses",
		Glossary:       "./learning/glossary.json",
		ConceptIndex:   "./learning/concept-index.json",
		CourseTemplate: "./learning/templates/course-template.json",
		ScreensDir:     "./learning/screens",
		ContentDir:     "./learning/content",
		ExercisesDir:   "./learning/exercises",
		StaticDir:      "./learning/static",
		ExtractedDir:   "C:/Go/sisflow-learning-module-v2/EXTRACTED",
	}
}

func Load() (Config, error) {
	cfg := Default()

	path := os.Getenv("CONFIG_PATH")
	if path == "" {
		if _, err := os.Stat("./config.json"); err == nil {
			path = "./config.json"
		}
	}

	if path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return Config{}, fmt.Errorf("read config %q: %w", path, err)
		}
		if err := json.Unmarshal(data, &cfg); err != nil {
			return Config{}, fmt.Errorf("decode config %q: %w", path, err)
		}
	}

	// ENV overrides.
	if v := os.Getenv("ADDR"); v != "" {
		cfg.Addr = v
	}
	if v := os.Getenv("REGISTRY_PATH"); v != "" {
		cfg.RegistryPath = v
	}
	if v := os.Getenv("COURSES_INDEX"); v != "" {
		cfg.CoursesIndex = v
	}
	if v := os.Getenv("DATABASE_URL"); v != "" {
		cfg.DatabaseURL = v
	}
	if v := os.Getenv("EXTRACTED_DIR"); v != "" {
		cfg.ExtractedDir = v
	}

	// ─── Registry ─────────────────────────────────────

	regData, err := os.ReadFile(cfg.RegistryPath)
	if err != nil {
		return Config{}, fmt.Errorf("read registry %q: %w", cfg.RegistryPath, err)
	}
	registry, err := learningruntime.LoadRegistry(regData)
	if err != nil {
		return Config{}, fmt.Errorf("load registry %q: %w", cfg.RegistryPath, err)
	}
	cfg.Registry = registry

	// ─── Courses index ────────────────────────────────

	idx, err := learningruntime.LoadCourseIndex(cfg.CoursesIndex)
	if err != nil {
		return Config{}, fmt.Errorf("load courses index: %w", err)
	}
	cfg.Index = idx

	// ─── Store ────────────────────────────────────────

	cfg.Store = learningruntime.NewFileCourseStore(idx)

	return cfg, nil
}
