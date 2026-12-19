package main

import (
	"database/sql"
	"errors"
	"fmt"
	"flag"
	"html/template"
	_ "modernc.org/sqlite"
	"net/http"
	"os"
)

type App struct {
	Logger *Logger
	DB     *sql.DB
	dbfile string
	indexTemplate *template.Template
	partsTemplate *template.Template
	editPartTemplate *template.Template
	configurationTemplate *template.Template
	editConfigurationTemplate *template.Template
	errorDisplayTemplate *template.Template
}

const CURRENT_SCHEMA_VERSION int = 1

func setSchemaVersion(tx *sql.Tx) error {
	// NOTE: SQLite's builtin stuff
	_, err := tx.Exec(fmt.Sprintf("PRAGMA user_version = %d", CURRENT_SCHEMA_VERSION))
	return err
}

func getSchemaVersion(db *sql.DB) (int, error) {
	row, err := db.Query(`PRAGMA user_version;`)
	if row == nil {
		return 0, errors.New("Failed to get schema version.")
	}
	defer row.Close()
	if err != nil {
		return 0, errors.New("Failed to get schema version: " + err.Error())
	}
	if row.Next() {
		var version int
		err = row.Scan(&version)
		if err != nil {
			return 0, errors.New("Failed to parse schema version: " + err.Error())
		}
		return version, nil
	}
	return 0, errors.New("Empty query result.")
}

func createDatabaseTables(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	// NOTE: it is harmless to do a rollback after commit
	defer tx.Rollback()
	err = createPartsTable(tx)
	if err != nil {
		return err
	}
	err = createConfigurationsTable(tx)
	if err != nil {
		return err
	}
	err = setSchemaVersion(tx)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func migrateDatabaseTables(db *sql.DB, fromVersion int) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	// NOTE: it is harmless to do a rollback after commit
	defer tx.Rollback()
	err = migratePartsTable(tx, fromVersion)
	if err != nil {
		return err
	}
	err = migrateConfigurationsTable(tx, fromVersion)
	if err != nil {
		return err
	}
	err = setSchemaVersion(tx)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func indexHandler(writer http.ResponseWriter, request *http.Request, app *App) {
	var data = map[string]any{
		"DatabaseName": app.dbfile,
	}
	app.indexTemplate.Execute(writer, data)
}

func loadTemplates(app *App) {
	app.indexTemplate = template.Must(template.ParseFiles("web/templates/index.html", "web/templates/menu.html"))
	app.partsTemplate = template.Must(template.ParseFiles("web/templates/parts.html", "web/templates/menu.html"))
	app.editPartTemplate = template.Must(template.ParseFiles("web/templates/edit_part.html", "web/templates/menu.html"))
	app.configurationTemplate = template.Must(template.ParseFiles("web/templates/configurations.html", "web/templates/menu.html"))
	app.editConfigurationTemplate = template.Must(template.ParseFiles("web/templates/edit_configuration.html", "web/templates/menu.html"))
	app.errorDisplayTemplate = template.Must(template.ParseFiles("web/templates/error_display.html", "web/templates/menu.html"))
}

func main() {
	app := &App{}
	database := flag.String("database","","Database file (required)")
	logfile := flag.String("log", "", "Logfile (optional)")
	flag.Parse()

	if *database == "" {
		fmt.Println("--database is required")
		flag.Usage()
		os.Exit(1)
	}
	app.dbfile = *database
	if *logfile != "" {
		app.Logger = createLogger( *logfile )
	} else {
		app.Logger = createLogger("piac.log")
	}
	if app.Logger == nil {
		os.Exit(1)
	}
	defer app.Logger.Close()

	var err error
	app.DB, err = sql.Open("sqlite", "file:"+app.dbfile+"?_foreign_keys=on")
	if err != nil {
		app.Logger.Error("Failed to open database: " + err.Error())
		os.Exit(1)
	}
	loadTemplates( app )
	defer app.DB.Close()
	_, err = os.Stat(app.dbfile)
	if os.IsNotExist(err) {
		app.Logger.Info("Creating new database.")
		err := createDatabaseTables(app.DB)
		if err != nil {
			app.Logger.Error("Failed to create database: ", err)
			os.Exit(1)
		}
		// create file
	} else {
		app.Logger.Info("Opening existing database.")
		version, err := getSchemaVersion(app.DB)
		if err != nil {
			app.Logger.Error("Failed to get schema version: " + err.Error())
			os.Exit(1)
		}
		if version != CURRENT_SCHEMA_VERSION {
			err = migrateDatabaseTables(app.DB, version)
			if err != nil {
				app.Logger.Error("Failed to migrate database: " + err.Error())
				os.Exit(1)
			}
		}
	}

	var enabled int

	err = app.DB.QueryRow("PRAGMA foreign_keys").Scan(&enabled)
	if err != nil {
		app.Logger.Error("Failed to query foreign keys.")
		return
	}

	imagesServer := http.FileServer(http.Dir("./images"))
	http.Handle("/images/", http.StripPrefix("/images/", imagesServer))
	fileServer := http.FileServer(http.Dir("./web/static"))
	http.Handle("/static/", http.StripPrefix("/static/", fileServer))
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { indexHandler(w, r, app) })
	http.HandleFunc("/index.html", func(w http.ResponseWriter, r *http.Request) { indexHandler(w, r, app) })
	http.HandleFunc("/parts.html", func(w http.ResponseWriter, r *http.Request) { partsHandler(w, r, app) })
	http.HandleFunc("/edit_part.html", func(w http.ResponseWriter, r *http.Request) { editPartHandler(w, r, app) })
	http.HandleFunc("/configurations.html", func(w http.ResponseWriter, r *http.Request) { configurationHandler(w, r, app) })
	http.HandleFunc("/edit_configuration.html", func(w http.ResponseWriter, r *http.Request) { editConfigurationHandler(w, r, app) })
	http.ListenAndServe(":8080", nil)
}
