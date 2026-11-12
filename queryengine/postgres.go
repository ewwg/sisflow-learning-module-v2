package queryengine

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PhotoCandidate struct {
	ID     int64
	Code   string
	Path   string
	Source *string
}

type PostgreSQL struct {
	pool *pgxpool.Pool
}

func NewPostgreSQL(pool *pgxpool.Pool) *PostgreSQL {
	return &PostgreSQL{
		pool: pool,
	}
}

func (db *PostgreSQL) FindPhotos(
	ctx context.Context,
	query Query,
	limit int,
) ([]PhotoCandidate, error) {
	if db == nil || db.pool == nil {
		return nil, fmt.Errorf("postgresql pool is nil")
	}

	if limit <= 0 {
		limit = 100
	}

	sql, args, err := New().Build(query)
	if err != nil {
		return nil, fmt.Errorf("build photo query: %w", err)
	}

	sql = `
SELECT
    id,
    code,
    path,
    source
FROM photos
WHERE ` + sql + `
ORDER BY id
LIMIT ` + fmt.Sprintf("%d", limit)

	rows, err := db.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("query photos: %w", err)
	}
	defer rows.Close()

	result := make([]PhotoCandidate, 0)

	for rows.Next() {
		var photo PhotoCandidate

		if err := rows.Scan(
			&photo.ID,
			&photo.Code,
			&photo.Path,
			&photo.Source,
		); err != nil {
			return nil, fmt.Errorf("scan photo: %w", err)
		}

		result = append(result, photo)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate photos: %w", err)
	}

	return result, nil
}
func (db *PostgreSQL) FindPhotosByPayload(
	ctx context.Context,
	payload []byte,
	limit int,
) ([]PhotoCandidate, error) {
	query, err := ParsePhotoQuery(payload)
	if err != nil {
		return nil, err
	}

	return db.FindPhotos(ctx, query, limit)
}