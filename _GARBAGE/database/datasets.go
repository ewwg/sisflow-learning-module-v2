package database


import (
	"database/sql"
)



type Dataset struct {

	ID int64

	Name string

	Description string

}


func AddDataset(
	db *sql.DB,
	dataset Dataset,
)(int64,error){


	result,err :=
		db.Exec(
			`
			INSERT INTO datasets
			(
				name,
				description
			)

			VALUES
			(
				?,
				?
			)
			`,
			dataset.Name,
			dataset.Description,
		)


	if err != nil {
		return 0,err
	}


	return result.LastInsertId()

}