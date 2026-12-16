package main

import (
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"strconv"
)

type PartData struct {
	Brand       string
	Model       string
	Description string
	Price       int32
	Size        string
	Color       string
	Condition   string
	Image       string
	Id		string	
}

// Main function for displaying parts list in parts.html
func partsHandler(writer http.ResponseWriter, request *http.Request, db *sql.DB, dbname string) {
	var action string = request.FormValue("action")
	switch action {
	case "save":
		savePartAction( writer, request, db, dbname )
	case "delete":
		deletePartAction( writer, request, db, dbname )
	default:
		showPartsAction( writer, db, dbname )
	}
}

func showPartsAction( writer http.ResponseWriter, db *sql.DB, dbname string ) {
	parts, err := getParts(db)
	if err != nil {
			// TODO: display a generic error and print error in the log
	} else {
		var data = map[string]any{
			"PartData" : parts,
			"DatabaseName" : dbname,
		}
		partsTemplate.Execute(writer, data)
	}
}

func savePartAction( writer http.ResponseWriter, request *http.Request, db *sql.DB, dbname string ) {
	var id = request.FormValue("id")
	partDataFromRequest, err := getPartDataFromRequest(request)
	var data = map[string]string{
		"DatabaseName":dbname,
	}
	if err != nil {
		// TODO: display a generic mesage and print details in the log
		data["ErrorMessage"] = "Failed to get data from form: " + err.Error()
		saveResultTemplate.Execute(writer, data)
		return
	} else {
		if partDataFromRequest.Brand != "" {
			if id == "" {
				// saving new item
				err := insertPart(db, partDataFromRequest)
				if err != nil {
					// TODO: display a generic mesage and print details in the log
					data["ErrorMessage"] = "Failed to save new item: " + err.Error()
					saveResultTemplate.Execute(writer, data)
					return
				}
			} else {
				// update existing item
				err := updatePart(db, partDataFromRequest)
				if err != nil {
					// TODO: display a generic mesage and print details in the log
					data["ErrorMessage"] = "Failed to save item: " + err.Error()
					saveResultTemplate.Execute(writer, data)
					return
				}
			}
		}
	}
	// if everything is OK then display the Parts list
	showPartsAction( writer, db, dbname )
}

func deletePartAction( writer http.ResponseWriter, request *http.Request, db *sql.DB, dbname string ) {
	var id string = request.FormValue("id")
	if id == "" {
		fmt.Println("Deleting Part with empty id is forbidden")
		os.Exit(1)
	} else {
		err := deletePart( db, id )
		if err != nil {
			// TODO: display a generic mesage and print details in the log
			failureMessage := "Failed to delete item with id: " + id + ", error: " + err.Error()
			var data = map[string]string{
				"DatabaseName" : dbname,
				"ErrorMessage" : failureMessage,
			}
			saveResultTemplate.Execute(writer, data)
			return
		}
	}
	// if everything is OK then display the Parts list
	showPartsAction( writer, db, dbname )
}

// Helper function that convert GET method params to PartData
func getPartDataFromRequest( request *http.Request ) (PartData, error) {
	var brand = request.FormValue("brand")
	var model = request.FormValue("model")
	var description = request.FormValue("description")
	var price_string = request.FormValue("price")
	var image = request.FormValue("image")
	var id = request.FormValue("id")
	var size = request.FormValue("size")
	var color = request.FormValue("color")
	var condition = request.FormValue("condition")
	var n int64
	var err error
	var price int32 = 0
	n, err = strconv.ParseInt(price_string, 10, 32)
	if err != nil {
		return PartData{}, err
	}
	price = int32(n)
	return  PartData{brand, model, description, price, size, color, condition, image, id}, nil
}

