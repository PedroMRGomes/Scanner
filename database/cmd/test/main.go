package main

import (
	"context"
	"time"

	"scannerDatabase"
)

func main() {
	ctx := context.Background()
	conn := "postgres://user1:pass@localhost:5432/esdb?sslmode=disable"

	db, err := database.ConnectToDB(conn)
	if err != nil {
		panic(err)
	}
	defer db.Close()

	t := time.Now()

	err = database.SaveScan(db, ctx, "13.10.10.10", 8080, t, true)
	if err != nil {
		panic(err)
	}
}