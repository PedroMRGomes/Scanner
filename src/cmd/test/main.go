package main

import (
	"context"
	"fmt"
	"time"

	"honeyshare-scanner"
)

func main() {
	ctx := context.Background()
	conn := "postgres://user1:password@localhost:5432/testdb?sslmode=disable"

	db, err := scanner.ConnectToDB(conn)
	if err != nil {
		panic(err)
	}
	defer db.Close()

	t := time.Now()

	sc := scanner.ScanJSON{Ip: "13.13.13.10", Port: "8080", Protocol: "HTTP", Scanned_at: t}

	err = scanner.SaveScan(db, ctx, sc, true)
	if err != nil {
		panic(err)
	}

	var scans []scanner.ScanJSON

	scans, err = scanner.GetScanByIp(db, ctx, "13.13.13.10")

	fmt.Println(scans)
}
