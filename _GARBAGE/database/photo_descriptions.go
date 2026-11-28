package database

import "database/sql"

type PhotoDescription struct {
	ID         int64
	PhotoID    int64
	JsonData   string
	Model      string
	Version    string
	SourcePath string
}

func PhotoDescriptionExists(
	db *sql.DB,
	photoID int64,
	sourcePath string,
) (bool, error) {

	var id int64

	err := db.QueryRow(`
		SELECT id
		FROM photo_descriptions
		WHERE photo_id = ?
		  AND source_path = ?
		LIMIT 1
	`,
		photoID,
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

func AddPhotoDescription(
	db *sql.DB,
	description PhotoDescription,
) (int64, error) {

	result, err := db.Exec(`
		INSERT INTO photo_descriptions (
			photo_id,
			json_data,
			model,
			version,
			source_path
		)
		VALUES (?, ?, ?, ?, ?)
	`,
		description.PhotoID,
		description.JsonData,
		description.Model,
		description.Version,
		description.SourcePath,
	)

	if err != nil {
		return 0, err
	}

	return result.LastInsertId()
}