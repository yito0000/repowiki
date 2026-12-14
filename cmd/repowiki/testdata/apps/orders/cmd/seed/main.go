// Command seed fills the local database with sample data.
package main

import (
	"context"
	"database/sql"
	"log"
	"os"

	"example.com/orders/seed"
	"example.com/orders/store"
)

func main() {
	db, err := sql.Open("mysql", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	if err := (seed.Seeder{Store: &store.Store{DB: db}, Reporter: seed.Quiet{}}).Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}
