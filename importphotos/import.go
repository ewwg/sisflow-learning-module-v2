package importphotos

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/sisflow/learning-module/database"
)

func Run(db *sql.DB) error {
	locations, err := database.GetAllDatasetLocations(db)
	if err != nil {
		return err
	}

	for _, location := range locations {
		fmt.Println("Location:", location.ID, location.RootPath)

		if err := importLocation(db, location); err != nil {
			return err
		}
	}

	return nil
}

func importLocation(db *sql.DB, location database.DatasetLocation) error {
	return filepath.WalkDir(
		location.RootPath,
		func(path string, entry os.DirEntry, err error) error {

			if err != nil {
				return err
			}

			if entry.IsDir() {
				return nil
			}

			if !isImage(entry.Name()) {
				return nil
			}

			fileName := entry.Name()
			photoID := strings.TrimSuffix(
				fileName,
				filepath.Ext(fileName),
			)

			relativePath, err := filepath.Rel(
				location.RootPath,
				path,
			)
			if err != nil {
				return err
			}

			exists, err := photoExists(
				db,
				location.ID,
				photoID,
			)
			if err != nil {
				return err
			}

			if exists {
				return nil
			}

			id, err := database.AddPhoto(db, database.Photo{
				LocationID:   location.ID,
				PhotoID:      photoID,
				FileName:     fileName,
				RelativePath: relativePath,
			})
			if err != nil {
				return err
			}

			fmt.Printf(
				"  photo: %d | %s | %s\n",
				id,
				photoID,
				relativePath,
			)

			return nil
		},
	)
}

func photoExists(
	db *sql.DB,
	locationID int64,
	photoID string,
) (bool, error) {

	var id int64

	err := db.QueryRow(`
		SELECT id
		FROM photos
		WHERE location_id = ?
		  AND photo_id = ?
		LIMIT 1
	`,
		locationID,
		photoID,
	).Scan(&id)

	if err == sql.ErrNoRows {
		return false, nil
	}

	if err != nil {
		return false, err
	}

	return true, nil
}

func isImage(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".jpg", ".jpeg", ".png", ".webp":
		return true
	default:
		return false
	}
}

