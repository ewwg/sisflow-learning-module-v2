package httpapi

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
)

const (
	maxTelemetryBatchBytes      = 1 << 20 // 1 MiB
	maxTelemetryBatchEvents     = 100
	maxTelemetryEventTypeLength = 128
)

type TelemetryHandler struct {
	DB *sql.DB
}

type telemetryEvent struct {
	SessionID string          `json:"session_id"`
	TaskID    string          `json:"task_id"`
	EventType string          `json:"event_type"`
	Payload   json.RawMessage `json:"payload"`
}

type telemetryBatch struct {
	Events []telemetryEvent `json:"events"`
}

func (h *TelemetryHandler) Handle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if h == nil || h.DB == nil {
		http.Error(w, "telemetry database is not configured", http.StatusServiceUnavailable)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxTelemetryBatchBytes)
	defer r.Body.Close()

	decoder := json.NewDecoder(r.Body)

	var batch telemetryBatch
	if err := decoder.Decode(&batch); err != nil {
		var maxBytesError *http.MaxBytesError
		if errors.As(err, &maxBytesError) {
			http.Error(w, "telemetry batch is too large", http.StatusRequestEntityTooLarge)
			return
		}

		http.Error(w, "Invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Reject additional JSON values or trailing garbage.
	var extra interface{}
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		http.Error(w, "Invalid JSON: request must contain exactly one JSON value", http.StatusBadRequest)
		return
	}

	if len(batch.Events) > maxTelemetryBatchEvents {
		http.Error(
			w,
			fmt.Sprintf("telemetry batch exceeds maximum of %d events", maxTelemetryBatchEvents),
			http.StatusRequestEntityTooLarge,
		)
		return
	}

	if len(batch.Events) == 0 {
		writeTelemetryResponse(w, 0, 0)
		return
	}

	tx, err := h.DB.Begin()
	if err != nil {
		http.Error(w, "begin telemetry transaction: "+err.Error(), http.StatusInternalServerError)
		return
	}

	defer func() {
		if err := tx.Rollback(); err != nil && !errors.Is(err, sql.ErrTxDone) {
			log.Printf("telemetry rollback error: %v", err)
		}
	}()

	insertStmt, err := tx.Prepare(`
		INSERT INTO public.telemetry_events (session_id, task_id, event_type, payload)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT DO NOTHING
	`)
	if err != nil {
		http.Error(w, "prepare telemetry insert: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer insertStmt.Close()

	inserted := 0

	for i, event := range batch.Events {
		event.SessionID = strings.TrimSpace(event.SessionID)
		event.EventType = strings.TrimSpace(event.EventType)

		if event.SessionID == "" || event.SessionID == "anonymous" {
			http.Error(
				w,
				fmt.Sprintf("event %d: valid session_id is required", i),
				http.StatusBadRequest,
			)
			return
		}

		if event.EventType == "" {
			http.Error(
				w,
				fmt.Sprintf("event %d: event_type is required", i),
				http.StatusBadRequest,
			)
			return
		}

		if len(event.EventType) > maxTelemetryEventTypeLength {
			http.Error(
				w,
				fmt.Sprintf("event %d: event_type exceeds maximum length of %d", i, maxTelemetryEventTypeLength),
				http.StatusBadRequest,
			)
			return
		}

		if len(event.Payload) == 0 {
			event.Payload = json.RawMessage(`{}`)
		}

		if !json.Valid(event.Payload) {
			http.Error(
				w,
				fmt.Sprintf("event %d: payload must be valid JSON", i),
				http.StatusBadRequest,
			)
			return
		}

		var sessionExists bool
		if err := tx.QueryRow(
			`SELECT EXISTS (SELECT 1 FROM public.sessions WHERE id = $1)`,
			event.SessionID,
		).Scan(&sessionExists); err != nil {
			http.Error(
				w,
				fmt.Sprintf("check session for event %d: %v", i, err),
				http.StatusInternalServerError,
			)
			return
		}

		if !sessionExists {
			http.Error(
				w,
				fmt.Sprintf(
					"event %d: session %q does not exist; create the session before sending telemetry",
					i,
					event.SessionID,
				),
				http.StatusBadRequest,
			)
			return
		}

		taskID := sql.NullString{
			String: event.TaskID,
			Valid:  strings.TrimSpace(event.TaskID) != "",
		}

		result, err := insertStmt.Exec(
			event.SessionID,
			taskID,
			event.EventType,
			event.Payload,
		)
		if err != nil {
			http.Error(
				w,
				fmt.Sprintf("insert telemetry event %d: %v", i, err),
				http.StatusInternalServerError,
			)
			return
		}

		rowsAffected, err := result.RowsAffected()
		if err != nil {
			http.Error(
				w,
				fmt.Sprintf("count inserted telemetry event %d: %v", i, err),
				http.StatusInternalServerError,
			)
			return
		}

		inserted += int(rowsAffected)
	}

	if err := tx.Commit(); err != nil {
		http.Error(
			w,
			"commit telemetry transaction: "+err.Error(),
			http.StatusInternalServerError,
		)
		return
	}

	duplicates := len(batch.Events) - inserted
	writeTelemetryResponse(w, inserted, duplicates)
}

func writeTelemetryResponse(w http.ResponseWriter, inserted, duplicates int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"ok":         true,
		"inserted":   inserted,
		"duplicates": duplicates,
	})
}
