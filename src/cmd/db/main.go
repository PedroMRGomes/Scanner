package main

import (
	"context"
	"fmt"
	"scanner/settings"
	"time"

	"scanner"
)

func main() {
	ctx := context.Background()
	conn := fmt.Sprintf("postgres://%s:%s@%s/%s?%s", settings.DATABASE_USER, settings.DATABASE_PASS, settings.DATABASE_HOST, settings.DATABASE_NAME, settings.DATABASE_SSL)

	db, err := scanner.ConnectToDB(conn)
	if err != nil {
		panic(err)
	}
	defer db.Close()

	t := time.Now()

	sc := scanner.ScanJSON{IP: "13.13.13.10", PORT: "8080", PROTOCOL: "HTTP", SCANNED_AT: t}

	err = scanner.SaveScan(db, ctx, sc, true)
	if err != nil {
		panic(err)
	}

	var scans []scanner.ScanJSON

	scans, err = scanner.GetScanByIp(db, ctx, "13.13.13.10")

	fmt.Println(scans)
}
