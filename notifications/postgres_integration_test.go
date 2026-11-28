package notifications

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	_ "github.com/lib/pq"
)

// Requires a dedicated test database with notifications/migrations/001_notification_physical_layer.sql applied.
// Never uses DATABASE_URL: this test creates and removes isolated notification rows.
func openNotificationIntegrationDB(t *testing.T) (*sql.DB, string) {
	t.Helper()
	dsn := strings.TrimSpace(os.Getenv("SISFLOW_TEST_DATABASE_URL"))
	if dsn == "" {
		t.Skip("set SISFLOW_TEST_DATABASE_URL to run PostgreSQL notification integration tests")
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatalf("open PostgreSQL: %v", err)
	}
	db.SetMaxOpenConns(4)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		t.Fatalf("ping PostgreSQL: %v", err)
	}
	key := fmt.Sprintf("notification-it-%d", time.Now().UnixNano())
	return db, key
}

func TestPostgresIntegrationNotificationLifecycleAndIdempotency(t *testing.T) {
	db, recipient := openNotificationIntegrationDB(t)
	defer db.Close()
	defer func() { _, _ = db.Exec(`DELETE FROM public.notifications WHERE recipient_key = $1`, recipient) }()

	ctx := context.Background()
	store := NewStore(db)
	sourceID := "event-" + recipient
	message := Notification{UserID: recipient, Type: "integration_test", Title: "Integration notification", Body: "Lifecycle test"}
	message.SourceEventID = &sourceID

	created, inserted, err := store.Create(ctx, message)
	if err != nil {
		t.Fatalf("create notification: %v", err)
	}
	if !inserted || created.ID <= 0 || created.UserID != recipient {
		t.Fatalf("unexpected created notification: inserted=%v item=%+v", inserted, created)
	}

	// A second delivery registration for the same channel must update one row, not duplicate it.
	delivery, err := store.UpsertDelivery(ctx, Delivery{NotificationID: created.ID, Channel: ChannelInApp, Status: "sent", AttemptCount: 1, SentAt: timePtr(time.Now().UTC())})
	if err != nil {
		t.Fatalf("create delivery: %v", err)
	}
	delivery2, err := store.UpsertDelivery(ctx, Delivery{NotificationID: created.ID, Channel: ChannelInApp, Status: "sent", AttemptCount: 2, SentAt: timePtr(time.Now().UTC())})
	if err != nil {
		t.Fatalf("update delivery: %v", err)
	}
	if delivery.ID != delivery2.ID || delivery2.AttemptCount != 2 {
		t.Fatalf("delivery upsert duplicated or failed to update: first=%+v second=%+v", delivery, delivery2)
	}
	var deliveryCount int
	if err := db.QueryRow(`SELECT count(*) FROM public.notification_deliveries WHERE notification_id=$1`, created.ID).Scan(&deliveryCount); err != nil {
		t.Fatal(err)
	}
	if deliveryCount != 1 {
		t.Fatalf("delivery rows=%d, want 1", deliveryCount)
	}

	// Replay the same source event: it must return the original notification.
	replayed, inserted, err := store.Create(ctx, message)
	if err != nil {
		t.Fatalf("replay notification: %v", err)
	}
	if inserted || replayed.ID != created.ID {
		t.Fatalf("replay created duplicate: inserted=%v original=%d replay=%d", inserted, created.ID, replayed.ID)
	}

	// Exercise the actual HTTP handler against PostgreSQL-backed storage.
	handler := &HTTPHandler{Store: store}
	get := httptest.NewRequest("GET", "/api/v1/notifications?"+url.Values{"user_id": {recipient}}.Encode(), nil)
	getResponse := httptest.NewRecorder()
	handler.Handle(getResponse, get)
	if getResponse.Code != 200 {
		t.Fatalf("GET status=%d body=%s", getResponse.Code, getResponse.Body.String())
	}
	var payload struct {
		Notifications []Notification `json:"notifications"`
		Limit         int            `json:"limit"`
		Offset        int            `json:"offset"`
	}
	if err := json.Unmarshal(getResponse.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode GET response: %v", err)
	}
	if len(payload.Notifications) != 1 || payload.Notifications[0].ID != created.ID {
		t.Fatalf("unexpected GET payload: %+v", payload)
	}

	readRequest := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/notifications/%d/read?user_id=%s", created.ID, url.QueryEscape(recipient)), nil)
	readResponse := httptest.NewRecorder()
	handler.Handle(readResponse, readRequest)
	if readResponse.Code != 204 {
		t.Fatalf("mark-read status=%d body=%s", readResponse.Code, readResponse.Body.String())
	}

	items, err := store.List(ctx, recipient, 50, 0, false)
	if err != nil {
		t.Fatalf("list after read: %v", err)
	}
	if len(items) != 1 || items[0].ReadAt == nil {
		t.Fatalf("read_at was not persisted: %+v", items)
	}
	unread, err := store.List(ctx, recipient, 50, 0, true)
	if err != nil {
		t.Fatalf("list unread: %v", err)
	}
	if len(unread) != 0 {
		t.Fatalf("unread list contains read notification: %+v", unread)
	}

	// Verify durable state through a fresh connection pool (restart boundary).
	dsn := strings.TrimSpace(os.Getenv("SISFLOW_TEST_DATABASE_URL"))
	db2, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db2.Close()
	itemsAfterReconnect, err := NewStore(db2).List(ctx, recipient, 50, 0, false)
	if err != nil {
		t.Fatalf("list after reconnect: %v", err)
	}
	if len(itemsAfterReconnect) != 1 || itemsAfterReconnect[0].ReadAt == nil {
		t.Fatalf("notification did not survive reconnect: %+v", itemsAfterReconnect)
	}
}
