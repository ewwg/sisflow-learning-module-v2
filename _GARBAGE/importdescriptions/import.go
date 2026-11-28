package importdescriptions

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/sisflow/learning-module/database"
)


type Description struct {
	PhotoID  interface{} `json:"photo_id"`
	FileName string      `json:"file_name"`
	Model    string      `json:"model"`
	Version  string      `json:"version"`
}

func Run(
	db *sql.DB,
	jsonDir string,
	photoDir string,
) error {

	locationID, err := findLocation(
		db,
		photoDir,
	)
	if err != nil {
		return err
	}

	fmt.Println("Photo directory:", photoDir)
	fmt.Println("Location ID:", locationID)
	fmt.Println("JSON directory:", jsonDir)
	fmt.Println()

	info, err := os.Stat(jsonDir)
	if err != nil {
		return err
	}

	if info.IsDir() {
		return importJSONDirectory(
			db,
			jsonDir,
			locationID,
		)
	}

	return importJSONFile(
		db,
		jsonDir,
		locationID,
	)
}

func findLocation(
	db *sql.DB,
	photoDir string,
) (int64, error) {

	inputPath, err := filepath.Abs(photoDir)
	if err != nil {
		return 0, err
	}

	inputPath = filepath.Clean(inputPath)

	rows, err := db.Query(`
		SELECT id, root_path
		FROM dataset_locations
	`)
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	for rows.Next() {

		var (
			locationID int64
			rootPath   string
		)

		if err := rows.Scan(
			&locationID,
			&rootPath,
		); err != nil {
			return 0, err
		}

		dbPath, err := filepath.Abs(rootPath)
		if err != nil {
			return 0, err
		}

		dbPath = filepath.Clean(dbPath)

		if strings.EqualFold(
			inputPath,
			dbPath,
		) {
			return locationID, nil
		}
	}

	if err := rows.Err(); err != nil {
		return 0, err
	}

	return 0, fmt.Errorf(
		"dataset location not found: %s",
		photoDir,
	)
}

func importJSONDirectory(
	db *sql.DB,
	jsonDir string,
	locationID int64,
) error {

	return filepath.WalkDir(
		jsonDir,
		func(
			path string,
			entry os.DirEntry,
			err error,
		) error {

			if err != nil {
				fmt.Printf(
					"WALK ERROR: %v\n",
					err,
				)

				// Не останавливаем весь импорт.
				return nil
			}

			if entry.IsDir() {
				return nil
			}

			if strings.ToLower(
				filepath.Ext(entry.Name()),
			) != ".json" {
				return nil
			}

			// Ошибка одного JSON не должна
			// остановить обработку остальных.
			if err := importJSONFile(
				db,
				path,
				locationID,
			); err != nil {

				fmt.Printf(
					"IMPORT ERROR: %v\n",
					err,
				)
			}

			return nil
		},
	)
}

func importJSONFile(
	db *sql.DB,
	path string,
	locationID int64,
) error {

	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return err
	}

	absolutePath = filepath.Clean(absolutePath)

	// --------------------------------------------------
	// Проверяем, был ли этот JSON уже успешно импортирован.
	// --------------------------------------------------

	imported, err := database.IsJSONFileImported(
		db,
		absolutePath,
	)
	if err != nil {
		return err
	}

	if imported {

		fmt.Printf(
			"SKIP: already imported: %s\n",
			absolutePath,
		)

		return nil
	}

	// --------------------------------------------------
	// Читаем файл.
	// --------------------------------------------------

	data, err := os.ReadFile(path)
	if err != nil {

		_ = database.MarkJSONFailed(
			db,
			absolutePath,
			err.Error(),
		)

		fmt.Printf(
			"READ ERROR: %s\n",
			absolutePath,
		)

		fmt.Printf(
			"  %v\n",
			err,
		)

		return nil
	}

	// --------------------------------------------------
	// Разбираем массив описаний.
	// --------------------------------------------------

	var rawDescriptions []json.RawMessage

	if err := json.Unmarshal(
		data,
		&rawDescriptions,
	); err != nil {

		fmt.Printf(
			"INVALID JSON: %s\n",
			absolutePath,
		)

		fmt.Printf(
			"  %v\n",
			err,
		)

		// Файл запоминаем как failed.
		// При следующем запуске его можно
		// будет обработать после исправления.
		if markErr := database.MarkJSONFailed(
			db,
			absolutePath,
			err.Error(),
		); markErr != nil {

			fmt.Printf(
				"  cannot mark failed: %v\n",
				markErr,
			)
		}

		// НЕ возвращаем ошибку.
		// Переходим к следующему JSON.
		return nil
	}

	fmt.Printf(
		"FILE: %s | descriptions: %d\n",
		absolutePath,
		len(rawDescriptions),
	)

	importedCount := 0
	duplicateCount := 0

	// --------------------------------------------------
	// Обрабатываем каждое описание отдельно.
	// --------------------------------------------------

	for index, raw := range rawDescriptions {

		var description Description

		if err := json.Unmarshal(
			raw,
			&description,
		); err != nil {

			fmt.Printf(
				"  description %d: INVALID: %v\n",
				index+1,
				err,
			)

			continue
		}

		if description.FileName == "" {

			fmt.Printf(
				"  description %d: SKIP: file_name отсутствует\n",
				index+1,
			)

			continue
		}

		// --------------------------------------------------
		// Находим фотографию.
		// --------------------------------------------------

		photoID, err := database.FindPhotoByFileName(
			db,
			locationID,
			description.FileName,
		)

		if err != nil {

			if err == sql.ErrNoRows {

				fmt.Printf(
					"  PHOTO NOT FOUND: location=%d file=%s\n",
					locationID,
					description.FileName,
				)

				continue
			}

			return err
		}

		// --------------------------------------------------
		// Проверяем уникальность:
		//
		// photo_id + source_path
		// --------------------------------------------------

		exists, err := database.PhotoDescriptionExists(
			db,
			photoID,
			absolutePath,
		)

		if err != nil {
			return err
		}

		if exists {

			fmt.Printf(
				"  DUPLICATE: %s | source=%s\n",
				description.FileName,
				absolutePath,
			)

			duplicateCount++

			continue
		}

		// --------------------------------------------------
		// Добавляем описание.
		// --------------------------------------------------


////

descriptionID, err := database.AddPhotoDescription(
    db,
    database.PhotoDescription{
        PhotoID:    photoID,
        JsonData:   string(raw),
        Model:      description.Model,
        Version:    description.Version,
        SourcePath: absolutePath,
    },
)
if err != nil {
    fmt.Printf(
        "ERROR: %s | photo=%d | %v\n",
        absolutePath,
        photoID,
        err,
    )
    continue
}

if err := database.IndexPhotoDescription(
    db,
    photoID,
    descriptionID,
    string(raw),
); err != nil {
    fmt.Printf(
        "INDEX ERROR: %s | photo=%d | description=%d | %v\n",
        absolutePath,
        photoID,
        descriptionID,
        err,
    )
    continue
}

fmt.Printf(
    "IMPORTED: description=%d | photo=%d | %s\n",
    descriptionID,
    photoID,
    description.FileName,
)

////






		
		importedCount++
fmt.Printf(
    "IMPORTED: description=%d | photo=%d | %s\n",
    descriptionID,
    photoID,
    description.FileName,
)
	}

	// --------------------------------------------------
	// Только после обработки всего JSON
	// помечаем его imported.
	// --------------------------------------------------

	if err := database.MarkJSONImported(
		db,
		absolutePath,
		importedCount,
		duplicateCount,
	); err != nil {
		return err
	}

	fmt.Printf(
		"DONE: %s | imported=%d | duplicates=%d\n",
		absolutePath,
		importedCount,
		duplicateCount,
	)

	fmt.Println()

	return nil
}