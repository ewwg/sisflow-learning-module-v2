package queryengine

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestPostgreSQLFindPhotos(t *testing.T) {
	dsn := os.Getenv("SISFLOW_DATABASE_URL")

	if dsn == "" {
		t.Skip("SISFLOW_DATABASE_URL is not set")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	db := NewPostgreSQL(pool)

	query := Query{
		All: []Condition{
			{
				Path:  "subjects[].visual_gender_presentation",
				Op:    "eq",
				Value: "female",
			},
			{
				Path:  "subjects[].garment.identification.type",
				Op:    "eq",
				Value: "shorts",
			},
		},
	}

	photos, err := db.FindPhotos(ctx, query, 50)
	if err != nil {
		t.Fatal(err)
	}

	t.Logf("found %d photos", len(photos))

	for _, photo := range photos {
		t.Logf(
			"id=%d code=%s path=%s",
			photo.ID,
			photo.Code,
			photo.Path,
		)
	}
}