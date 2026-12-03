package main

import (
	"context"
	"log"
	"os"

	"github.com/pressly/goose/v3"
	"go-auth-lab/internal/database"
)

func main() {
	log.SetFlags(0)
	if len(os.Args) < 2 {
		log.Fatal("usage: go run ./cmd/migrate <up|down|status|version|create NAME sql>")
	}
	if err := goose.SetDialect("postgres"); err != nil {
		log.Fatal(err)
	}
	// Creating a migration does not require a running database.
	if os.Args[1] == "create" {
		if err := goose.RunContext(context.Background(), "create", nil, "migrations", os.Args[2:]...); err != nil {
			log.Fatal(err)
		}
		return
	}
	db, err := database.Open("DATABASE_URL", database.DefaultURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err := goose.RunContext(context.Background(), os.Args[1], db, "migrations", os.Args[2:]...); err != nil {
		log.Fatal(err)
	}
}
