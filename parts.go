package main

import (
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
	Id          string
}

// Main function for displaying parts list in parts.html
func partsHandler(writer http.ResponseWriter, request *http.Request, app *App) {
	var action string = request.FormValue("action")
	switch action {
	case "copy":
		copyPartAction(writer, request, app)
	case "delete":
		deletePartAction(writer, request, app)
	case "save":
		savePartAction(writer, request, app)
	default:
		showPartsAction(writer, app)
	}
}

func showPartsAction(writer http.ResponseWriter, app *App) {
	parts, err := getParts(app.DB)
	var data = map[string]any{
		"DatabaseName": app.dbname,
	}
	if err != nil {
		data["ErrorMessage"] = "Failed to get Part."
		app.errorDisplayTemplate.Execute(writer, data)
		app.Logger.Error("Failed to get Part: " + err.Error())
		return
	} 
	data["PartData"] = parts
	app.partsTemplate.Execute(writer, data)
}

func copyPartAction(writer http.ResponseWriter, request *http.Request, app *App) {
	// get Id
	// call database copy
	var id = request.FormValue("id")
	err := copyPart( app.DB, id )
	if err != nil {
		var data = map[string]any{
			"DatabaseName": app.dbname,
			"ErrorMessage" : "Failed to copy Part.",
		}
		app.errorDisplayTemplate.Execute(writer, data)
		app.Logger.Error("Failed to copy Part: " + err.Error())
		return
	}
	showPartsAction(writer, app) 
}

func savePartAction(writer http.ResponseWriter, request *http.Request, app *App) {
	var id = request.FormValue("id")
	partDataFromRequest, err := getPartDataFromRequest(request)
	var data = map[string]string{
		"DatabaseName": app.dbname,
	}
	if err != nil {
		data["ErrorMessage"] = "Failed to get data from form."
		app.errorDisplayTemplate.Execute(writer, data)
		app.Logger.Error("Failed to get data from form: " + err.Error())
		return
	} else {
		if partDataFromRequest.Brand != "" {
			if id == "" {
				// saving new item
				err := insertPart(app.DB, partDataFromRequest)
				if err != nil {
					data["ErrorMessage"] = "Failed to save new item."
					app.errorDisplayTemplate.Execute(writer, data)
					app.Logger.Error("Failed to save new item: " + err.Error())
					return
				}
			} else {
				// update existing item
				err := updatePart(app.DB, partDataFromRequest)
				if err != nil {
					data["ErrorMessage"] = "Failed to save item."
					app.errorDisplayTemplate.Execute(writer, data)
					app.Logger.Error("Failed to save item: " + err.Error())
					return
				}
			}
		}
	}
	// if everything is OK then display the Parts list
	showPartsAction(writer, app)
}

func deletePartAction(writer http.ResponseWriter, request *http.Request, app *App) {
	var id string = request.FormValue("id")
	if id == "" {
		fmt.Println("Deleting Part with empty id is forbidden")
		os.Exit(1)
	} else {
		err := deletePart(app.DB, id)
		if err != nil {
			failureMessage := "Failed to delete item."
			var data = map[string]string{
				"DatabaseName": app.dbname,
				"ErrorMessage": failureMessage,
			}
			app.errorDisplayTemplate.Execute(writer, data)
			app.Logger.Error("Failed to delete item: " + err.Error())
			return
		}
	}
	// if everything is OK then display the Parts list
	showPartsAction(writer, app)
}

// Helper function that convert GET method params to PartData
func getPartDataFromRequest(request *http.Request) (PartData, error) {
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
	return PartData{brand, model, description, price, size, color, condition, image, id}, nil
}
