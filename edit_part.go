package main

import (
	"net/http"
)

// Main function for displaying edited part in edit_part.html
func editPartHandler(writer http.ResponseWriter, request *http.Request, app *App ) {
	var id = request.FormValue("id")
	var partData PartData

	if id == "" {
		// a completely new empty entry, nothing to do
	} else {
		// existing entry, load data for editing
		var err error
		partData, err = getPart(app.DB, id)
		if err != nil {
			app.Logger.Error( "Failed to get part: " + err.Error())
			// TODO: display error on web too
		}
	}
	var data = map[string]any{
		"PartData": partData,
		partData.Condition+"_checked_state" : "checked",
		"DatabaseName" : app.dbname,
	}
	err := edit_partTemplate.Execute(writer, data)
	if err != nil {
		app.Logger.Error("Failed to display edited item: " + err.Error())
		// TODO: display error on web too
	}
}
