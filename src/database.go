package scanner

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/driver/pgdriver"
)

type ScanJSON struct {
	IP         string    `json:"Ip"`
	PORT       string    `json:"Port"`
	PROTOCOL   string    `json:"Protocol"`
	PAYLOAD    []byte	 `json:"Payload"`
	SCANNED_AT time.Time `json:"Scanned_at"`
}

type IpScanned struct {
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
Recebe a db, o context, um Scan a guardar (struct),
para além destes recebe também um booleano que
indica se este IP está a servir algo nesta porta(true) ou não(false)

Exemplo:
saveScan(db, ctx, sc, true)
*/
func SaveScan(db bun.IDB, ctx context.Context, sc ScanJSON, serving bool) error {

	err := saveIpScanned(db, ctx, sc, serving)

	if err != nil {
		return fmt.Errorf("Error while tring to save scan instance on Database.")
	}

	return nil
}

/*
Obtem uma slice com todos os Scans com o wanted IP

Exemplo:
GetScanByIp(db, ctx, "13.13.13.10")
*/
func GetScanByIp(database *bun.DB, ctx context.Context, wantedIp string) ([]ScanJSON, error) {

	var scans []ScanJSON
	var scansTemp []IpScanned

	err := database.NewSelect().Model(&scansTemp).Where("ip = ?", wantedIp).Scan(ctx)

	if err != nil {
		return nil, fmt.Errorf("Error while trying to get scans from desired IP")
	}

	for i := range scansTemp {
		scans = append(scans, ScanJSON{
			IP:         scansTemp[i].Ip,
			PORT:       scansTemp[i].Port,
			PROTOCOL:   scansTemp[i].Protocol,
			PAYLOAD:    scansTemp[i].Payload,
			SCANNED_AT: scansTemp[i].Scanned_at,
		})
	}

	return scans, nil
}

/*
Comunicação com a DB é feita nesta função,
sem acesso direto do scanner (função "privada")
*/
func saveIpScanned(database bun.IDB, ctx context.Context, sc ScanJSON, serving bool) error {

	if serving == true {
		scan := &IpScanned{
			Ip:         sc.IP,
			Port:       sc.PORT,
			Protocol:   sc.PROTOCOL,
			Errors:     !serving, //Error é sempre inverso ao serving
			Payload:    sc.PAYLOAD,
			Scanned_at: sc.SCANNED_AT,
		}

		_, err := database.NewInsert().Model(scan).Exec(ctx)

		if err != nil {
			return fmt.Errorf("Error while tring to save scan instance on Database.")
		}
	} else {
		scan := &IpScanned{
			Ip:         sc.IP,
			Port:       sc.PORT,
			Protocol:   sc.PROTOCOL,
			Errors:     !serving, //Error é sempre inverso ao serving
			Payload:    nil,
			Scanned_at: sc.SCANNED_AT,
		}

		_, err := database.NewInsert().Model(scan).Exec(ctx)

		if err != nil {
			return fmt.Errorf("Error while tring to save scan instance on Database.")
		}
	}

	return nil
}
