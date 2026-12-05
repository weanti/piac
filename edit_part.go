package main

import (
	"database/sql"
	"fmt"
	"net/http"
)

// Main function for displaying edited part in edit_part.html
func editPartHandler(writer http.ResponseWriter, request *http.Request, db *sql.DB, dbname string) {
	var id = request.FormValue("id")
	var partData PartData

	if id == "" {
		// a completely new empty entry, nothing to do
	} else {
		// existing entry, load data for editing
		var err error
		partData, err = getPart(db, id)
		if err != nil {
			fmt.Println(err)
		}
	}
	var data = map[string]any{
		"PartData": partData,
		partData.Condition+"_checked_state" : "checked",
		"DatabaseName" : dbname,
	}
	err := edit_partTemplate.Execute(writer, data)
	if err != nil {
		fmt.Println(err)
	}
}
