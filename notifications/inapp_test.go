package notifications

import (
	"context"
	"database/sql/driver"
	"errors"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// capturedArg перехватывает фактическое значение аргумента INSERT
type capturedArg struct {
	val driver.Value
}

func (c *capturedArg) Match(v driver.Value) bool {
	c.val = v
	return true
}

// In-App: проверяем сам INSERT — колонки и порядок аргументов
func TestInAppSenderInsert(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	createdAt := &capturedArg{}
	mock.ExpectExec(`INSERT INTO notifications`).
		WithArgs(
			int64(42),           // user_id
			"Напоминание",       // title
			"Текст уведомления", // body
			"inapp",             // channel
			"sent",              // status
			createdAt,           // created_at
		).
		WillReturnResult(sqlmock.NewResult(1, 1))

	sender := NewInAppSender(db)
	err = sender.Send(context.Background(), Message{
		UserID: 42,
		Title:  "Напоминание",
		Body:   "Текст уведомления",
	})
	if err != nil {
		t.Fatalf("insert failed: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}

	// created_at должен быть UTC
	ts, ok := createdAt.val.(time.Time)
	if !ok {
		t.Fatalf("created_at is %T, want time.Time", createdAt.val)
	}
	if ts.Location() != time.UTC {
		t.Errorf("created_at location = %v, want UTC", ts.Location())
	}
}

// Ошибка БД оборачивается и уводит канал в fallback
func TestInAppSenderDBError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectExec(`INSERT INTO notifications`).
		WithArgs(int64(1), "t", "b", "inapp", "sent", sqlmock.AnyArg()).
		WillReturnError(errors.New("db down"))

	sender := NewInAppSender(db)
	err = sender.Send(context.Background(), Message{UserID: 1, Title: "t", Body: "b"})
	if err == nil || err.Error() != "inapp save failed: db down" {
		t.Fatalf("expected 'inapp save failed: db down', got: %v", err)
	}
}
