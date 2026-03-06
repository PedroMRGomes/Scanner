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

type Ip_scanned struct {
	bun.BaseModel `bun:"table:ip_scanned"`

	Id         int64     `bun:",type:serial,notnull,pk,autoincrement"`
	Ip         string    `bun:",type:varchar(15),notnull"`
	Port       string    `bun:",type:text,notnull"`
	Protocol   string    `bun:",type:text,notnull"`
	Errors     bool      `bun:",type:boolean,notnull"`
	Payload    []byte    `bun:",type:bytea"`
	Scanned_at time.Time `bun:",type:timestamp(0),notnull"`
}

/*
	 	Recebe uma connection string com dados da BD

		Exemplo:
		postgres://*USERNAME*:*DATABASE_PASSWORD*@*HOST*:PORT/*DATABASE_NAME*?sslmode=disable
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

/*
	Recebe a db, o context, IP, a porta, protocolo e o timestamp do scan,

para além destes recebe também um booleano que
indica se este IP está a servir algo nesta porta(true) ou não(false)

	Exemplo:
	saveScan(db, ctx, "10.10.10.10", "8080", "HTTP", time.Now(), 1)
*/
func SaveScan(database *bun.DB, ctx context.Context, ip_scan string, port_scan string, proto string, instant time.Time, serving bool) error {

	if serving == true {
		scan := &Ip_scanned{
			Ip:         ip_scan,
			Port:       port_scan,
			Protocol:   proto,
			Errors:     !serving, //Error é sempre inverso ao serving
			Payload:    append(make([]byte, 1), 0x43),
			Scanned_at: instant,
		}

		_, err := database.NewInsert().Model(scan).Exec(ctx)

		if err != nil {
			return fmt.Errorf("Error while tring to save scan instance on Database.")
		}

	} else {
		scan := &Ip_scanned{
			Ip:         ip_scan,
			Port:       port_scan,
			Protocol:   proto,
			Errors:     !serving, //Error é sempre inverso ao serving
			Payload:    nil,
			Scanned_at: instant,
		}

		_, err := database.NewInsert().Model(scan).Exec(ctx)

		if err != nil {
			return fmt.Errorf("Error while tring to save scan instance on Database.")
		}
	}

	return nil
}

func GetScanByIp(database *bun.DB, ctx context.Context, wantedIp string) ([]Ip_scanned, error) {
	var scans []Ip_scanned

	err := database.NewSelect().Model(&scans).Where("ip = ?", wantedIp).Scan(ctx)

	if err != nil {
		return nil, fmt.Errorf("Error while trying to get scans from desired IP")
	}

	return scans, nil
}
