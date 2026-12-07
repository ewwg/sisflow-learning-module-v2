// governance-bootstrap validates and publishes the three checked-in Governance
// example graphs. It is an explicit operator command; the HTTP server never
// invokes it during startup.
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	_ "github.com/lib/pq"

	"github.com/sisflow/learning-module/internal/config"
	"github.com/sisflow/learning-module/internal/governance"
)

type example struct {
	file string
	kind governance.GraphType
}

func main() {
	examplesDir := flag.String("examples-dir", "governance/examples/v1", "directory containing the three Governance graph JSON examples")
	actorFlag := flag.String("actor", "", "audit actor (default: GOVERNANCE_BOOTSTRAP_ACTOR or governance-bootstrap)")
	timeout := flag.Duration("timeout", 30*time.Second, "overall bootstrap timeout")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}
	if cfg.DatabaseURL == "" {
		log.Fatal("database_url is empty; set DATABASE_URL or configure it in config.json")
	}

	actor := *actorFlag
	if actor == "" {
		actor = os.Getenv("GOVERNANCE_BOOTSTRAP_ACTOR")
	}
	if actor == "" {
		actor = "governance-bootstrap"
	}

	db, err := sql.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(4)
	if err := db.Ping(); err != nil {
		log.Fatalf("ping database: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	store := governance.NewGraphStore(db)
	items := []example{
		{file: "organization.example.json", kind: governance.GraphOrganization},
		{file: "workflow.example.json", kind: governance.GraphWorkflow},
		{file: "workflow-v3.example.json", kind: governance.GraphWorkflow},
		{file: "policy.example.json", kind: governance.GraphPolicy},
	}

	for _, item := range items {
		path := filepath.Join(*examplesDir, item.file)
		raw, err := os.ReadFile(path)
		if err != nil {
			log.Fatalf("read %s: %v", path, err)
		}
		var identity struct {
			ContractVersion int    `json:"contract_version"`
			ID              string `json:"graph_id"`
			Version         int    `json:"version"`
		}
		if err := json.Unmarshal(raw, &identity); err != nil {
			log.Fatalf("decode identity in %s: %v", path, err)
		}
		doc := governance.Document{
			ContractVersion: identity.ContractVersion,
			GraphType:       item.kind,
			ID:              identity.ID,
			Version:         identity.Version,
			Definition:      json.RawMessage(raw),
		}
		if err := governance.ValidateDocument(doc, nil, nil); err != nil {
			log.Fatalf("validate %s: %v", path, err)
		}
		result, err := store.EnsurePublished(ctx, doc, actor)
		if err != nil {
			log.Fatalf("bootstrap %s: %v", path, err)
		}
		_, status, err := store.Get(ctx, item.kind, doc.ID, doc.Version)
		if err != nil {
			log.Fatalf("verify %s: %v", path, err)
		}
		if status != "published" {
			log.Fatalf("verify %s: expected published, got %q", path, status)
		}
		var drafts, published int
		err = db.QueryRowContext(ctx, `
			SELECT count(*) FILTER (WHERE event_type='graph_draft_created'),
			       count(*) FILTER (WHERE event_type='graph_published')
			FROM public.governance_graph_events
			WHERE graph_type=$1 AND graph_id=$2 AND graph_version=$3`,
			item.kind, doc.ID, doc.Version,
		).Scan(&drafts, &published)
		if err != nil {
			log.Fatalf("verify audit events for %s: %v", path, err)
		}
		if drafts < 1 || published < 1 {
			log.Fatalf("verify audit events for %s: expected draft and publish events, got draft=%d publish=%d", path, drafts, published)
		}
		fmt.Printf("%s: %s/%s v%d status=%s result=%s audit(draft=%d,published=%d)\n",
			item.file, item.kind, doc.ID, doc.Version, status, result, drafts, published)
	}
	fmt.Println("Governance example graph bootstrap completed successfully.")
}
