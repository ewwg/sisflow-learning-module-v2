package ai

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestDataAccessCatalogMarksImplementedAndDeferredSources(t *testing.T) {
	catalog := DataSources()
	found := map[string]DataSource{}
	for _, source := range catalog {
		found[source.ID] = source
	}
	for _, id := range []string{"answers", "interactions", "telemetry", "sessions", "learning_history", "concept_states", "mechanic_states", "review_states", "knowledge_base", "conversation_history"} {
		if found[id].Availability != "available" {
			t.Errorf("source %q availability = %q", id, found[id].Availability)
		}
	}
	if found["journal"].Availability != "todo" {
		t.Fatal("journal must remain TODO")
	}
	if found["notifications"].Availability != "not_implemented" {
		t.Fatal("notifications must not be presented as implemented")
	}
}

func TestDataAccessReadAnswersReturnsRecordedEvidence(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	observed := time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC)
	row := map[string]any{"record_id": "42", "session_id": "session-1", "event_type": "learning_answer_submitted", "observed_at": observed, "value": map[string]any{"answer": "free text"}}
	raw, _ := json.Marshal(row)
	mock.ExpectQuery(regexp.QuoteMeta("SELECT jsonb_build_object('record_id',te.id::text")).
		WithArgs("local-user", "", "", "", sqlmock.AnyArg(), sqlmock.AnyArg(), 10, 0).
		WillReturnRows(sqlmock.NewRows([]string{"jsonb_build_object"}).AddRow(raw))
	result, err := (&DataAccess{DB: db}).Read(context.Background(), "local-user", DataReadRequest{SourceID: "answers", Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Records) != 1 {
		t.Fatalf("records=%d, want 1", len(result.Records))
	}
	if result.Records[0].ConfidenceKind != DataConfidenceRecorded || result.Records[0].SessionID != "session-1" {
		t.Fatalf("bad provenance: %+v", result.Records[0])
	}
	var value map[string]any
	if err := json.Unmarshal(result.Records[0].Value, &value); err != nil {
		t.Fatal(err)
	}
	if value["answer"] != "free text" {
		t.Fatalf("answer not preserved: %s", result.Records[0].Value)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestDataAccessEnforcesSingleUserAndDeferredSources(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	reader := &DataAccess{DB: db}
	if _, err := reader.Read(context.Background(), "someone-else", DataReadRequest{SourceID: "sessions"}); err == nil {
		t.Fatal("expected single-user scope rejection")
	}
	if _, err := reader.Read(context.Background(), "local-user", DataReadRequest{SourceID: "journal"}); !errors.Is(err, ErrDataSourceUnavailable) {
		t.Fatalf("journal error=%v", err)
	}
	if _, err := reader.Read(context.Background(), "local-user", DataReadRequest{SourceID: "not-a-source"}); !errors.Is(err, ErrUnknownDataSource) {
		t.Fatalf("unknown source error=%v", err)
	}
	if _, err := reader.Read(context.Background(), "local-user", DataReadRequest{SourceID: "answers", Limit: 201}); err == nil {
		t.Fatal("expected limit rejection")
	}
}
