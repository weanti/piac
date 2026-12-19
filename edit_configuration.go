package main

import (
	"net/http"
)

// Main function for displaying edited configuration in edit_configuration.html.
func editConfigurationHandler(writer http.ResponseWriter, request *http.Request, app *App) {
	var id = request.FormValue("id")
	var configurationData ConfigurationData

	var data = map[string]any{
		"DatabaseName": app.dbfile,
	}
	// id = "" -> unsaved item: blank page (just opened) OR new item that has no (database Id) yet
	if id == "" {
		// it's a completely new empty entry, nothing to do
	} else { // saved = existing item
		// load data for editing
		var err error
		configurationData, err = getConfiguration(app.DB, id)
		if err != nil {
			data["ErrorMessage"] = "Failed to get Configuration."
			app.errorDisplayTemplate.Execute(writer, data)
			app.Logger.Error("Failed to get Configuration:" + err.Error())
		}
	}
	freeParts, err := getParts(app.DB)
	if err != nil {
		data["ErrorMessage"] = "Failed to get Parts."
		app.errorDisplayTemplate.Execute(writer, data)
		app.Logger.Error("Failed to get Parts: " + err.Error())
	}
	for _, usedpart := range configurationData.Parts {
		for i, freepart := range freeParts {
			if usedpart.Id == freepart.Id {
				freeParts = remove(freeParts, i)
			}
		}
	}
	configurationData.Price = 0
	for _, usedpart := range configurationData.Parts {
		configurationData.Price += usedpart.Price
	}
	data["ConfigurationData"] = configurationData
	data["FreeParts"] = freeParts
	app.editConfigurationTemplate.Execute(writer, data)
}
