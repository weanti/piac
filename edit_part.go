package main

import (
	"net/http"
)

// Main function for displaying edited part in edit_part.html
func editPartHandler(writer http.ResponseWriter, request *http.Request, app *App) {
	var id = request.FormValue("id")
	var partData PartData
	var data = map[string]any{
		"DatabaseName": app.dbfile,
	}

	if id == "" {
		// a completely new empty entry, nothing to do
	} else {
		// existing entry, load data for editing
		var err error
		partData, err = getPart(app.DB, id)
		if err != nil {
			app.Logger.Error("Failed to get Part: " + err.Error())
			data["ErrorMessage"] = "Failed to get Part."
			app.errorDisplayTemplate.Execute(writer, data)
			return
		}
	}
	data["PartData"] = partData
	data[partData.Condition+"_checked_state"] = "checked"
	data["DatabaseName"] = app.dbfile
	err := app.editPartTemplate.Execute(writer, data)
	if err != nil {
		app.Logger.Error("Failed to display edited item: " + err.Error())
		data["ErrorMessage"] = "Failed to display edited item."
		app.errorDisplayTemplate.Execute(writer, data)
	}
}
