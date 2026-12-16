package main

import (
	"database/sql"
	"errors"
	"fmt"
	"html/template"
	_ "modernc.org/sqlite"
	"net/http"
	"os"
)


// TODO: write a logger function:
// log( LEVEL, User message, log message)
// displays user message on the error_display page, the log message is written to the log

var indexTemplate = template.Must( template.ParseFiles("web/templates/index.html","web/templates/menu.html") )
var partsTemplate = template.Must( template.ParseFiles("web/templates/parts.html","web/templates/menu.html") )
var edit_partTemplate = template.Must( template.ParseFiles("web/templates/edit_part.html","web/templates/menu.html"))
var configurationTemplate = template.Must( template.ParseFiles("web/templates/configurations.html","web/templates/menu.html"))
var edit_configurationTemplate =  template.Must( template.ParseFiles("web/templates/edit_configuration.html","web/templates/menu.html"))
var error_displayTemplate = template.Must( template.ParseFiles("web/templates/error_display.html","web/templates/menu.html"))

const CURRENT_SCHEMA_VERSION int = 1

func setSchemaVersion(tx *sql.Tx) error {
	// NOTE: SQLite's builtin stuff
	_, err := tx.Exec(fmt.Sprintf("PRAGMA user_version = %d", CURRENT_SCHEMA_VERSION)) 
	return err
}

func getSchemaVersion(db *sql.DB) (int, error) {
	row, err := db.Query(`PRAGMA user_version;`)
	if row == nil {
		return 0,errors.New("Failed to get schema version.")
	}
	defer row.Close()
	if err != nil {
		return 0,errors.New("Failed to get schema version: " + err.Error()) 
	}
	if row.Next() {
		var version int
		err = row.Scan(&version)
		if err != nil {
			return 0,errors.New("Failed to parse schema version: " + err.Error()) 
		}
		return version,nil
	}
	return 0,errors.New("Empty query result.") 
}

func createDatabaseTables(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	// NOTE: it is harmless to do a rollback after commit
	defer tx.Rollback()
	err = createPartsTable( tx )
	if err != nil {
		return err
	}
	err = createConfigurationsTable( tx )
	if err != nil {
		return err
	}
	err = setSchemaVersion( tx )
	if err != nil {
		return err
	}
	return tx.Commit()
}

func migrateDatabaseTables( db *sql.DB, fromVersion int ) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	// NOTE: it is harmless to do a rollback after commit
	defer tx.Rollback()
	err = migratePartsTable( tx, fromVersion )
	if err != nil {
		return err
	}
	err = migrateConfigurationsTable( tx, fromVersion )
	if err != nil {
		return err
	}
	err = setSchemaVersion( tx )
	if err != nil {
		return err
	}
	return tx.Commit()
}

func indexHandler( writer http.ResponseWriter, request *http.Request, dbname string ) {
	var data = map[string]any {
		"DatabaseName" : dbname,
	}
	indexTemplate.Execute( writer, data )
}

func main() {
	if len(os.Args) == 1 {
		fmt.Println("use <dbfile>")
		os.Exit(1)
	}
	var dbFile = os.Args[1]
	db, err := sql.Open("sqlite", "file:"+dbFile+"?_foreign_keys=on")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	defer db.Close()
	_, err = os.Stat( dbFile )
	if os.IsNotExist(err) {
		fmt.Println("Creating new database.")
		err := createDatabaseTables( db )
		if err != nil {
			fmt.Println("Failed to create database: ", err)
			os.Exit(1)
		}
		// create file
	} else {
		fmt.Println("Opening existing database.")
		version, err := getSchemaVersion(db)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		if version != CURRENT_SCHEMA_VERSION {
			err = migrateDatabaseTables( db, version )
			if err != nil {
				fmt.Println(err)
				os.Exit(1)
			}
		}
	}

	var enabled int

	err = db.QueryRow("PRAGMA foreign_keys").Scan(&enabled)
	if err != nil {
			fmt.Println("Failed to query foreign keys.")
			return
	}

	imagesServer := http.FileServer(http.Dir("./images"))
	http.Handle("/images/", http.StripPrefix("/images/", imagesServer))
	fileServer := http.FileServer(http.Dir("./web/static"))
	http.Handle("/static/", http.StripPrefix("/static/", fileServer))
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { indexHandler(w, r, dbFile) } )
	http.HandleFunc("/index.html", func(w http.ResponseWriter, r *http.Request) { indexHandler(w, r, dbFile) } )
	http.HandleFunc("/parts.html", func(w http.ResponseWriter, r *http.Request) { partsHandler(w, r, db, dbFile) } )
	http.HandleFunc("/edit_part.html", func( w http.ResponseWriter, r *http.Request) { editPartHandler(w, r, db, dbFile) } )
	http.HandleFunc("/configurations.html", func(w http.ResponseWriter, r *http.Request) {configurationHandler(w, r, db, dbFile) } )
	http.HandleFunc("/edit_configuration.html", func(w http.ResponseWriter, r *http.Request) { editConfigurationHandler(w, r, db, dbFile) } )
	http.ListenAndServe(":8080", nil)
}
