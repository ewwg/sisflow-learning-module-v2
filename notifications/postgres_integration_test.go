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

// Requires a dedicated test database with notification migrations 001 and 002 applied.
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

// integrationSender exercises MultiChannelService with a real PostgreSQL store
// while keeping external providers (SMTP/Telegram/Firebase) out of the test.
type integrationSender struct {
	channel Channel
	err     error
	calls   int
}

func (s *integrationSender) Channel() Channel { return s.channel }
func (s *integrationSender) Send(context.Context, Message) error {
	s.calls++
	return s.err
}

func TestPostgresIntegrationMultiChannelDeliveryLifecycle(t *testing.T) {
	db, recipient := openNotificationIntegrationDB(t)
	defer db.Close()
	defer func() { _, _ = db.Exec(`DELETE FROM public.notifications WHERE recipient_key = $1`, recipient) }()

	email := &integrationSender{channel: ChannelEmail, err: fmt.Errorf("smtp unavailable")}
	telegram := &integrationSender{channel: ChannelTelegram}
	service := NewService()
	service.SetStore(db)
	service.Register(email)
	service.Register(telegram)

	err := service.Send(context.Background(), Message{
		UserKey: recipient, Type: "integration_test", SourceEventID: "delivery-" + recipient,
		Title: "Multi-channel integration", Body: "Email fails; Telegram succeeds",
		Channels: []Channel{ChannelEmail, ChannelTelegram},
	})
	if err != nil {
		t.Fatalf("send with fallback: %v", err)
	}
	if email.calls != 1 || telegram.calls != 1 {
		t.Fatalf("unexpected sender calls: email=%d telegram=%d", email.calls, telegram.calls)
	}

	// Replaying the same source event must not call providers again, including
	// channels that failed during the original fallback attempt.
	err = service.Send(context.Background(), Message{
		UserKey: recipient, Type: "integration_test", SourceEventID: "delivery-" + recipient,
		Title: "Multi-channel integration", Body: "Email fails; Telegram succeeds",
		Channels: []Channel{ChannelEmail, ChannelTelegram},
	})
	if err != nil {
		t.Fatalf("replay send: %v", err)
	}
	if email.calls != 1 || telegram.calls != 1 {
		t.Fatalf("replay dispatched duplicate delivery: email=%d telegram=%d", email.calls, telegram.calls)
	}

	var notificationID int64
	if err := db.QueryRow(`SELECT id FROM public.notifications WHERE recipient_key=$1 AND source_event_id=$2`, recipient, "delivery-"+recipient).Scan(&notificationID); err != nil {
		t.Fatalf("load persisted notification: %v", err)
	}

	type deliveryRow struct {
		channel   string
		status    string
		attempts  int
		lastError sql.NullString
	}
	rows, err := db.Query(`SELECT channel, status, attempt_count, last_error
		FROM public.notification_deliveries WHERE notification_id=$1 ORDER BY channel`, notificationID)
	if err != nil {
		t.Fatalf("query persisted deliveries: %v", err)
	}
	defer rows.Close()
	got := make(map[string]deliveryRow)
	for rows.Next() {
		var item deliveryRow
		if err := rows.Scan(&item.channel, &item.status, &item.attempts, &item.lastError); err != nil {
			t.Fatal(err)
		}
		got[item.channel] = item
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("delivery rows=%d, want 2: %+v", len(got), got)
	}
	if item := got[string(ChannelEmail)]; item.status != "suppressed" || item.attempts != 1 || !item.lastError.Valid || item.lastError.String != "smtp unavailable" {
		t.Errorf("unexpected email delivery state: %+v", item)
	}
	if item := got[string(ChannelTelegram)]; item.status != "sent" || item.attempts != 1 || item.lastError.Valid {
		t.Errorf("unexpected telegram delivery state: %+v", item)
	}

	var notificationCount int
	if err := db.QueryRow(`SELECT count(*) FROM public.notifications WHERE recipient_key=$1 AND source_event_id=$2`, recipient, "delivery-"+recipient).Scan(&notificationCount); err != nil {
		t.Fatal(err)
	}
	if notificationCount != 1 {
		t.Fatalf("notifications=%d, want exactly one", notificationCount)
	}
}

type retryCaptureSender struct {
	channel Channel
	calls   int
	message Message
	err     error
}

func (s *retryCaptureSender) Channel() Channel { return s.channel }
func (s *retryCaptureSender) Send(_ context.Context, msg Message) error {
	s.calls++
	s.message = msg
	return s.err
}

// Requires migrations 001 and 002. It verifies persisted routing metadata,
// retry scheduling, lease ownership and recovery using a fresh worker instance.
func TestPostgresIntegrationRetryWorkerResumesFailedDelivery(t *testing.T) {
	db, recipient := openNotificationIntegrationDB(t)
	defer db.Close()
	defer func() { _, _ = db.Exec(`DELETE FROM public.notifications WHERE recipient_key=$1`, recipient) }()
	ctx := context.Background()
	store := NewStore(db)
	source := "retry-" + recipient
	n, inserted, err := store.Create(ctx, Notification{UserID: recipient, Type: "integration_test", Title: "Retry me", Body: "Persistent payload", SourceEventID: &source, Metadata: map[string]interface{}{"email": "retry@example.com"}})
	if err != nil || !inserted {
		t.Fatalf("create notification: inserted=%v err=%v", inserted, err)
	}
	delivery, err := store.BeginDelivery(ctx, n.ID, ChannelEmail)
	if err != nil {
		t.Fatal(err)
	}
	failure := "temporary SMTP outage"
	delivery.Status = "failed"
	delivery.LastError = &failure
	if err := store.FinishDelivery(ctx, delivery); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE public.notification_deliveries SET next_attempt_at=now()-interval '1 second' WHERE id=$1`, delivery.ID); err != nil {
		t.Fatal(err)
	}

	sender := &retryCaptureSender{channel: ChannelEmail}
	worker := NewRetryWorker(store, map[Channel]Sender{ChannelEmail: sender}, "integration-retry-worker")
	worker.BaseBackoff = time.Millisecond
	processed, err := worker.RunOnce(ctx)
	if err != nil {
		t.Fatalf("retry run: %v", err)
	}
	if processed != 1 || sender.calls != 1 {
		t.Fatalf("processed=%d calls=%d", processed, sender.calls)
	}
	if sender.message.Metadata["email"] != "retry@example.com" || sender.message.UserKey != recipient || sender.message.NotificationID != n.ID {
		t.Fatalf("persisted message payload not restored: %+v", sender.message)
	}
	var status string
	var attempts int
	if err := db.QueryRow(`SELECT status,attempt_count FROM public.notification_deliveries WHERE notification_id=$1 AND channel='email'`, n.ID).Scan(&status, &attempts); err != nil {
		t.Fatal(err)
	}
	if status != "sent" || attempts != 2 {
		t.Fatalf("delivery state status=%s attempts=%d", status, attempts)
	}
}

func TestPostgresIntegrationRetryWorkerReclaimsExpiredLease(t *testing.T) {
	db, recipient := openNotificationIntegrationDB(t)
	defer db.Close()
	defer func() { _, _ = db.Exec(`DELETE FROM public.notifications WHERE recipient_key=$1`, recipient) }()
	ctx := context.Background()
	store := NewStore(db)
	n, _, err := store.Create(ctx, Notification{UserID: recipient, Title: "Lease recovery", Body: "worker crashed"})
	if err != nil {
		t.Fatal(err)
	}
	d, err := store.BeginDelivery(ctx, n.ID, ChannelTelegram)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE public.notification_deliveries SET lease_until=now()-interval '1 second', claimed_by='crashed-worker' WHERE id=$1`, d.ID); err != nil {
		t.Fatal(err)
	}
	sender := &retryCaptureSender{channel: ChannelTelegram}
	worker := NewRetryWorker(store, map[Channel]Sender{ChannelTelegram: sender}, "replacement-worker")
	processed, err := worker.RunOnce(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if processed != 1 || sender.calls != 1 {
		t.Fatalf("expired lease was not reclaimed: processed=%d calls=%d", processed, sender.calls)
	}
}
