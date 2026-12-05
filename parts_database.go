package main

import (
    "database/sql"
	"fmt"
	"strconv"
)

// Create Parts database table
func createPartsTable(tx *sql.Tx) error {
	_, err := tx.Exec(`CREATE TABLE Parts(	Id INTEGER PRIMARY KEY,
						Brand TEXT NOT NULL,
						Model TEXT NOT NULL, 
						Description TEXT DEFAULT(''),
						Count INTEGER DEFAULT(1),
						Price INTEGER DEFAULT(0),
						Image TEXT,
						Size TEXT DEFAULT(''),
						Color TEXT DEFAULT(''),
						Condition TEXT DEFAULT('') );`)
	return err
}

// Get all parts from database
func getParts(db *sql.DB) []PartData {
	var parts []PartData
	rows, err := db.Query(`SELECT * from Parts;`)
	defer rows.Close()
	if err == nil {
		for rows.Next() {
			var partData PartData
			partData, err = sqlRowToPartData(rows)
			if err == nil {
				parts = append(parts, partData)
			}
		}
	} else {
		fmt.Println(err)
	}
	return parts
}

// Get specific part from database
func getPart(db *sql.DB, id string) (PartData, error) {
	var partData PartData
	rows, err := db.Query("SELECT * FROM Parts WHERE Id=?", id)
	defer rows.Close()
	if err == nil {
		if rows.Next() {
			partData, err = sqlRowToPartData(rows)
		}
		return partData, err
	}
	return PartData{},err
}

// Update the part in database. Part is identified by PartData.Id, the rest is the new data.
func updatePart(db *sql.DB, part PartData) error {
	_, err := db.Exec(	`UPDATE Parts SET (Brand, Model, Description, Count, Price, Size, Color, Condition, Image ) = ('` +
											part.Brand + `','` +
											part.Model + `','` +
											part.Description + `','` +
											strconv.Itoa( int(part.Count) ) + `','` +
											strconv.Itoa( int(part.Price) ) + `','` +
											part.Size + `','` +
											part.Color + `','` +
											part.Condition + `','` +
											part.Image + `' )` +
										` WHERE Id = ` + part.Id + `;` )
	return err
}
// Create new part in database.
func insertPart(db *sql.DB, partData PartData ) error {
	_, err := db.Exec(`INSERT INTO Parts (
									Brand,
									Model,
									Description,
									Count,
									Price,
									Size,
									Color,
									Condition,
									Image )
							VALUES ('` + partData.Brand + `','` +
										partData.Model + `','` +
										partData.Description + `',` +
										strconv.Itoa( int(partData.Count) ) + `,` +
										strconv.Itoa( int(partData.Price) ) + `,'` +
										partData.Size + `','` +
										partData.Color + `','` +
										partData.Condition + `','` +
										partData.Image + `');`)
	if err != nil {
		fmt.Println(err)
	}
	return err
}

func migratePartsTable( tx *sql.Tx, fromVersion int ) error {
	switch fromVersion {
	case 2:
		statements := []string {
		`ALTER TABLE Parts ADD COLUMN Size TEXT DEFAULT('')`,
		`ALTER TABLE Parts ADD COLUMN Color TEXT DEFAULT('')`,
		`ALTER TABLE Parts ADD COLUMN Condition TEXT DEFAULT('')`,
		}
		for _, statement := range statements {
			if _, err := tx.Exec(statement); err != nil {
				return err
			}
		}
	}
	return nil
}

func deletePart(db *sql.DB, id string) error {
	_, err := db.Exec("DELETE from Parts WHERE Id = ?", id )
	return err
 }

// Helper function to convert database query result to PartData
func sqlRowToPartData(rows *sql.Rows) (PartData, error) {
	var partData PartData
	var brand, model, description, size, color, condition, image, id *string
	var count *int16
	var price *int32

	err := rows.Scan(&id,
		&brand,
		&model,
		&description,
		&count,
		&price,
		&image,
		&size,
		&color,
		&condition)
	if err != nil {
		fmt.Println(err)
		return PartData{}, err
	}
	if brand != nil {
		partData.Brand = *brand
	}
	if model != nil {
		partData.Model = *model
	}
	if description != nil {
		partData.Description = *description
	}
	if count != nil {
		partData.Count = *count
	}
	if price != nil {
		partData.Price = *price
	}
	if size != nil {
		partData.Size = *size
	}
	if color != nil {
		partData.Color = *color
	}
	if condition != nil {
		partData.Condition = *condition
	}
	if image != nil {
		partData.Image = *image
	}
	if id != nil {
		partData.Id = *id
	}
	return partData, nil
}
