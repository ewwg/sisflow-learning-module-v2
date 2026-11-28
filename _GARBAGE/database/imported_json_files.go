package database

import "database/sql"

type ImportedJSONFile struct {
	ID           int64
	SourcePath   string
	Status       string
	Descriptions int
	Duplicates   int
	Error        sql.NullString
	ImportedAt   sql.NullString
}

func IsJSONFileImported(
	db *sql.DB,
	sourcePath string,
) (bool, error) {

	var id int64

	err := db.QueryRow(`
		SELECT id
		FROM imported_json_files
		WHERE source_path = ?
		  AND status = 'imported'
		LIMIT 1
	`,
		sourcePath,
	).Scan(&id)

	if err == sql.ErrNoRows {
		return false, nil
	}

	if err != nil {
		return false, err
	}

	return true, nil
}

func MarkJSONImported(
	db *sql.DB,
	sourcePath string,
	descriptions int,
	duplicates int,
) error {

	_, err := db.Exec(`
		INSERT INTO imported_json_files (
			source_path,
			status,
			descriptions,
			duplicates,
			error
		)
		VALUES (?, 'imported', ?, ?, NULL)

		ON CONFLICT(source_path)
		DO UPDATE SET
			status = 'imported',
			descriptions = excluded.descriptions,
			duplicates = excluded.duplicates,
			error = NULL,
			imported_at = CURRENT_TIMESTAMP
	`,
		sourcePath,
		descriptions,
		duplicates,
	)

	return err
}

func MarkJSONFailed(
	db *sql.DB,
	sourcePath string,
	errText string,
) error {

	_, err := db.Exec(`
		INSERT INTO imported_json_files (
			source_path,
			status,
			error
		)
		VALUES (?, 'failed', ?)

		ON CONFLICT(source_path)
		DO UPDATE SET
			status = 'failed',
			error = excluded.error,
			imported_at = CURRENT_TIMESTAMP
	`,
		sourcePath,
		errText,
	)

	return err
}