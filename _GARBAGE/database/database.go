package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

func Init(dbPath string) *sql.DB {


	dir :=
		filepath.Dir(dbPath)


	err :=
		os.MkdirAll(
			dir,
			0755,
		)


	if err != nil {
		log.Fatal(err)
	}


	db, err := sql.Open(
		"sqlite",
		dbPath,
	)

	if err != nil {
		log.Fatal(err)
	}


	err = CreateSchema(db)

	if err != nil {
		log.Fatal(err)
	}


	return db
}
type Photo struct {
	ID           int64
	LocationID   int64
	PhotoID      string
	FileName     string
	RelativePath string
}

func AddPhoto(db *sql.DB, photo Photo) (int64, error) {
	result, err := db.Exec(`
		INSERT INTO photos (
			location_id,
			photo_id,
			file_name,
			relative_path
		)
		VALUES (?, ?, ?, ?)
	`,
		photo.LocationID,
		photo.PhotoID,
		photo.FileName,
		photo.RelativePath,
	)

	if err != nil {
		return 0, err
	}

	return result.LastInsertId()
}

func OpenDatabase() ( *sql.DB, error) {

dbPath:="C:/Go/sisflow-learning-module-v2/data/sisflow.db"
	dir :=
		filepath.Dir(dbPath)


	err :=
		os.MkdirAll(
			dir,
			0755,
		)


	if err != nil {
		log.Fatal(err)
	}


	db, err := sql.Open(
		"sqlite",
		dbPath,
	)

	if err != nil {
		log.Fatal(err)
	}

fmt.Println(dir)

	return db, err
}

func FindPhoto(
	db *sql.DB,
	locationID int64,
	photoID string,
) (int64, error) {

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

	return id, err
}


func FindPhotoByFileName(
	db *sql.DB,
	locationID int64,
	fileName string,
) (int64, error) {

	var id int64

	err := db.QueryRow(`
		SELECT id
		FROM photos
		WHERE location_id = ?
		  AND file_name = ?
		LIMIT 1
	`,
		locationID,
		fileName,
	).Scan(&id)

	return id, err
}