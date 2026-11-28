package sampler

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sisflow/learning-module/queryengine"
)


func TestSamplerReturnsUniquePhotos(t *testing.T) {

	dsn := os.Getenv(
		"SISFLOW_DATABASE_URL",
	)

	if dsn == "" {
		t.Skip(
			"SISFLOW_DATABASE_URL not set",
		)
	}


	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)

	defer cancel()


	pool, err := pgxpool.New(
		ctx,
		dsn,
	)

	if err != nil {
		t.Fatal(err)
	}

	defer pool.Close()


	engine := queryengine.NewPostgreSQL(
		pool,
	)


	s := New(engine)


	payload := []byte(`
{
 "photo_query": {
   "all": [
     {
       "path":"subjects[].visual_gender_presentation",
       "op":"eq",
       "value":"female"
     },
     {
       "path":"subjects[].garment.identification.type",
       "op":"eq",
       "value":"shorts"
     }
   ]
 }
}
`)


	result, err := s.Sample(
		ctx,
		Request{
			Payload: payload,
			Count: 5,
			Seed: 42,
		},
	)


	if err != nil {
		t.Fatal(err)
	}


	if len(result.Photos) != 5 {

		t.Fatalf(
			"expected 5 photos, got %d",
			len(result.Photos),
		)
	}


	seen := map[int64]bool{}


	for _, p := range result.Photos {

		if seen[p.ID] {

			t.Fatalf(
				"duplicate photo id %d",
				p.ID,
			)
		}

		seen[p.ID] = true
	}

}