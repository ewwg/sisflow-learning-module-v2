package database

import (
	"database/sql"
)



type DatasetLocation struct {

	ID int64

	DatasetID int64

	RootPath string

}



func AddDatasetLocation(
	db *sql.DB,
	location DatasetLocation,
)(int64,error){


	result,err :=
		db.Exec(
			`
			INSERT INTO dataset_locations
			(
				dataset_id,
				root_path
			)

			VALUES
			(
				?,
				?
			)
			`,
			location.DatasetID,
			location.RootPath,
		)


	if err != nil {
		return 0,err
	}


	return result.LastInsertId()

}
func GetAllDatasetLocations(db *sql.DB) ([]DatasetLocation, error) {
	rows, err := db.Query(`
		SELECT id, dataset_id, root_path
		FROM dataset_locations
		ORDER BY id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var locations []DatasetLocation

	for rows.Next() {
		var location DatasetLocation

		if err := rows.Scan(
			&location.ID,
			&location.DatasetID,
			&location.RootPath,
		); err != nil {
			return nil, err
		}

		locations = append(locations, location)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return locations, nil
}