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

	sc := scanner.ScanJSON{IP: "1.1.1.10", PORT: "8080", PROTOCOL: "HTTP", PAYLOAD: []byte("a payload vem aqui"), SCANNED_AT: t}

	err = scanner.SaveScan(db, ctx, sc, true)
	if err != nil {
		panic(err)
	}

	var scans []scanner.ScanJSON

	scans, err = scanner.GetScanByIp(db, ctx, "1.1.1.10")

	fmt.Println(scans)
}
