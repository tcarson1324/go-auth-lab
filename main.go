package main

import (
	"go-auth-lab/internal/database"

	"log"
	"net/http"
)

func main() {
	db, err := database.Open("DATABASE_URL", database.DefaultURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	err = db.Ping()
	if err != nil {
		log.Fatal(err)
	}
	mux := NewRouter(db)
	err = http.ListenAndServe(":8080", mux)
	if err != nil {
		log.Fatal(err)
	}

}
