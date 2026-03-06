package main

import (
	"context"
	"fmt"
	"time"

	"scannerDatabase"
)

func main() {
	ctx := context.Background()
	conn := "postgres://user1:password@localhost:5432/testdb?sslmode=disable"

	db, err := database.ConnectToDB(conn)
	if err != nil {
		panic(err)
	}
	defer db.Close()

	t := time.Now()

	sc := database.ScanJSON{Ip: "13.13.13.10", Port: "8080", Protocol: "HTTP", Scanned_at: t}

	err = database.SaveScan(db, ctx, sc, true)
	if err != nil {
		panic(err)
	}

	var scans []database.ScanJSON

	scans, err = database.GetScanByIp(db, ctx, "13.13.13.10")

	fmt.Println(scans)
}
