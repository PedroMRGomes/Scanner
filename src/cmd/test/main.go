package main

import (
	"context"
	"fmt"
	"time"

	"scannerDatabase"
)

type ip_scanned struct {
	Id 			int64 	 	`bun:",type:serial,notnull,pk"`
	Ip			string		`bun:",type:varchar(15),notnull"`
	Port 		string		`bun:",type:text,notnull"`
	Protocol 	string		`bun:",type:text,notnull"`
	Errors 		bool 		`bun:",type:boolean,notnull"`
	Payload 	[]byte		`bun:",type:bytea,notnull"`
	Scanned_at 	time.Time	`bun:",type:timestamp(0),notnull"` 	
}

func main() {
	ctx := context.Background()
	conn := "postgres://user1:password@localhost:5432/testdb?sslmode=disable"

	db, err := database.ConnectToDB(conn)
	if err != nil {
		panic(err)
	}
	defer db.Close()

	t := time.Now()

	err = database.SaveScan(db, ctx, "13.13.13.10", "8080", "HTTP", t, true)
	if err != nil {
		panic(err)
	}

	err = database.SaveScan(db, ctx, "13.13.13.10", "8080", "HTTP", t, true)
	if err != nil {
		panic(err)
	}
	var scans []database.Ip_scanned

	scans, err = database.GetScanByIp(db, ctx, "13.13.13.10")

	fmt.Println(scans)
}