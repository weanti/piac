package main

import (
	"net/http"
	"database/sql"
)

// Main function for displaying edited configuration in edit_configuration.html.
func editConfigurationHandler(writer http.ResponseWriter, request *http.Request, db *sql.DB, dbname string) {
	var id = request.FormValue("id")
	var configurationData ConfigurationData

	// id = "" -> unsaved item: blank page (just opened) OR new item that has no (database Id) yet
	if id == "" {
		// it's a completely new empty entry, nothing to do
	} else { // saved = existing item
		// load data for editing
		var err error
		configurationData, err = getConfiguration(db, id)
		if err != nil {
			// TODO: display a generic error and print error in the log
		}
	}
	freeParts, err := getParts(db)
	if err != nil {
			// TODO: display a generic error and print error in the log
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
	var data = map[string]any{
		"ConfigurationData": configurationData,
		"FreeParts":     freeParts,
		"DatabaseName" : dbname,
	}
	edit_configurationTemplate.Execute(writer, data)
}
