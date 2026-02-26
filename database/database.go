package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/driver/pgdriver"
)

type ip_scanned struct {
	bun.BaseModel `bun:"table:ip_scanned"`

	IP			string		`bun:",type:varchar(16),notnull,pk"`
	Port 		int64		`bun:",type:int,notnull,pk"`
	Scanned_at 	time.Time	`bun:",type:timestamp(0),notnull"`
	Errors 		bool 		`bun:",type:boolean,notnull"`
	Payload 	[]byte		`bun:",type:bytea,notnull"`
}



/* 	Recebe uma connection string com dados da BD

	Exemplo:
	postgres://*USERNAME*:*DATABASE_PASSWORD*@localhost:5432/*DATABASE_NAME*?sslmode=disable
*/
func ConnectToDB(connString string) (*bun.DB, error) {

	sqldb := sql.OpenDB(pgdriver.NewConnector(
		pgdriver.WithDSN(connString),
	))

	var db = bun.NewDB(sqldb, pgdialect.New())

	err := db.Ping()

	if err != nil {
		return nil, fmt.Errorf("Error while trying to connect to Database.")
	}

	fmt.Println("Sucessfully connected to Database.")
	return db, nil
}

/*	 Recebe a db, o context, IP, a porta e o timestamp do scan, 
para além destes recebe também um booleano que 
indica se este IP está a servir algo nesta porta(true) ou não(false)

	Exemplo: 
	saveScan(db, ctx, 10.10.10.10, 8080, time.Now(), 1)

*/
func SaveScan(database *bun.DB, ctx context.Context, ip_scan string, port_scan int64, instant time.Time, serving bool) error {

	if serving == true {
		scan := &ip_scanned{
			IP: ip_scan, 
			Port: port_scan,
			Scanned_at: instant,
			Errors: !serving, 
			Payload: append(make([]byte, 1), 0x43), //Error é sempre inverso ao serving 
			} 

		_, err := database.NewInsert().Model(scan).Exec(ctx)

		if err != nil {
			return fmt.Errorf("Error while tring to save scan instance on Database.")
		}

	} else {
		scan := &ip_scanned{
			IP: ip_scan, 
			Port: port_scan, 
			Scanned_at: instant, 
			Errors: !serving, 
			Payload: nil,
			} 

		_, err := database.NewInsert().Model(scan).Exec(ctx)

		if err != nil {
			return fmt.Errorf("Error while tring to save scan instance on Database.")
		}
	}
	
	return nil 
	
}	
