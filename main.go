package main

import (
	"encoding/json"
	"io"

	_ "github.com/lib/pq"

	"database/sql"
	"log"
	"net/http"

	"examples/codelive/models"
)

func main() {
	setUpDB()
	server := http.NewServeMux()
	server.HandleFunc("POST /events", postEventHandler)
	server.HandleFunc("GET /event", getEventHandler)
	server.HandleFunc("GET /event/{id}", getEventByHandler)

	http.ListenAndServe(":8080", server)
}

func setUpDB() {
	db, err := sql.Open("postgres", "postgres://naneadmin:nane@localhost/events?sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}
	db.SetConnMaxLifetime(0)
	db.SetMaxIdleConns(50)
	db.SetMaxOpenConns(50)
	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}
}

func postEventHandler(res http.ResponseWriter, req *http.Request) {
	bytes, err := io.ReadAll(req.Body)
	if err != nil {
		res.WriteHeader(http.StatusInternalServerError)
		res.Write([]byte("error reading request body"))
	}
	defer req.Body.Close()

	var e models.EventCreatePayload
	err := json.Unmarshal(bytes, &e)
	if err != nil {
		res.WriteHeader(http.StatusBadRequest)
		res.Write([]byte("error when parsing request body"))
	}

}

func getEventHandler(res http.ResponseWriter, req *http.Request) {

}

func getEventByHandler(res http.ResponseWriter, req *http.Request) {

}
