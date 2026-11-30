package main

import (
	"database/sql"
	"fmt"
	"net/http"
	"strconv"
	"os"
)

type ConfigurationData struct {
	Name                string
	Description         string
	Price               int32
	AdditionalPrice     int32
	AdditionalPriceDesc string
	Parts               []PartData
	Id                  string
}

// Helper function that convert http method params to ConfigurationData
func getConfigurationDataFromRequest(request *http.Request, db *sql.DB) (ConfigurationData, error) {
	var name = request.FormValue("name")
	var description = request.FormValue("description")
	var price = request.FormValue("price")
	var additionalPrice = request.FormValue("additional_price")
	var additionalPriceDescription = request.FormValue("additional_price_desc")
	var id = request.FormValue("id")
	var n int64
	var p int32 = 0
	var err error
	n, err = strconv.ParseInt(price, 10, 32)
	if err != nil {
		return ConfigurationData{}, err
	}
	p = int32(n)
	var a int32 = 0
	n, err = strconv.ParseInt(additionalPrice, 10, 32)
	if err != nil {
		return ConfigurationData{}, err
	}
	a = int32(n)

	var parts []PartData
	// every checked item will go into the config
	// unchecked items will become free parts
	var partIds = request.Form["parts"]
	for _, partId := range partIds {
		part, err := getPart(db, partId)
		if err != nil {
			return ConfigurationData{}, err
		}
		parts = append(parts, part)
	}

	return ConfigurationData{name, description, p, a, additionalPriceDescription, parts, id}, nil
}

// Main function for displaying configurations in configurations.html.
func configurationHandler(writer http.ResponseWriter, request *http.Request, db *sql.DB) {
	var action string = request.FormValue("action")
	switch action {
	case "show":
		showConfigurationsAction( writer, db )
	case "save":
		saveConfigurationAction( writer, request, db )
	case "delete":
		deleteConfigurationAction( writer, request, db )
	default:
		fmt.Println("Unknown action. Exiting.")
		os.Exit(1)
	}
}

func showConfigurationsAction( writer http.ResponseWriter, db *sql.DB ) {
	configurations := getConfigurations(db)
	configurationTemplate.Execute(writer, configurations)
}

func saveConfigurationAction( writer http.ResponseWriter, request *http.Request, db *sql.DB ) {
	var id = request.FormValue("id")

	configurationDataFromRequest, err := getConfigurationDataFromRequest(request, db)
	if err != nil {
		failureMessage := "Failed to get data from form: " + err.Error()
		saveResultTemplate.Execute(writer, failureMessage)
		return
	}
	// reference data, name should be essential
	if configurationDataFromRequest.Name != "" {
		// id = "" -> unsaved item: blank page (just opened) OR new item that has no (database Id) yet
		if id == "" {
			err := insertConfiguration(db, configurationDataFromRequest)
			if err != nil {
				failureMessage := "Failed to save new item: " + err.Error()
				saveResultTemplate.Execute(writer, failureMessage)
				return
			}
		} else { // saved = existing item
			// if the request contains data (other then the id) then the edited data is sent for storing
			err := updateConfiguration(db, configurationDataFromRequest)
			if err != nil {
				failureMessage := "Failed to save item: " + err.Error()
				saveResultTemplate.Execute(writer, failureMessage)
				return
			}
		}
	}
	// if everything is OK then display the Configurations list
	showConfigurationsAction( writer, db )
}

func deleteConfigurationAction( writer http.ResponseWriter, request *http.Request, db *sql.DB ) {
	var id string = request.FormValue("id")
	if id == "" {
		fmt.Println("Deleting Part with empty id is forbidden")
		os.Exit(1)
	} else {
		err := deleteConfiguration(db, id)
		if err != nil {
			failureMessage := "Failed to delete item with id: " + id + ", error: " + err.Error()
			saveResultTemplate.Execute(writer, failureMessage)
			return
		}
	}
	// if everything is OK then display the Configurations list
	showConfigurationsAction( writer, db )
}
