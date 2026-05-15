package test

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"scanner/settings"
	"scanner"
	"scanner/test/mock"

	"github.com/stretchr/testify/suite"
	"github.com/uptrace/bun"
)

type DatabaseSuite struct {
	suite.Suite

	db    *bun.DB
	ctx   context.Context
	scan1 *scanner.ScanJSON
	scan2 *scanner.ScanJSON
	tx    bun.Tx
}

/*
Este metódo serve para não termos que iniciar a ligação a base de dados em cada teste
*/
func (ds *DatabaseSuite) SetupSuite() {

	conn := fmt.Sprintf("postgres://%s:%s@%s/%s?%s", settings.TEST_DATABASE_USER, settings.TEST_DATABASE_PASS, settings.TEST_DATABASE_HOST, settings.TEST_DATABASE_NAME, settings.TEST_DATABASE_SSL)

	db, err := scanner.ConnectToDB(conn)
	ds.Require().NoError(err)
	ds.Require().NotNil(db)

	ds.db = db
}

/*
Neste método todos os parametros dos testes sao inicializados
*/
func (ds *DatabaseSuite) SetupTest() {

	ds.ctx = context.Background()

	m := &mock.MockScan{}

	ds.scan1 = m.GenMockScanJSON(true)
	ds.scan2 = m.GenMockScanJSON(false)

	tx, err := ds.db.BeginTx(ds.ctx, &sql.TxOptions{})
	ds.Require().NoError(err)

	ds.tx = tx
}

/*
Fechamos a ligação a BD no fim da suite
*/
func (ds *DatabaseSuite) TearDownSuite() {
	err := ds.db.Close()
	ds.NoError(err)
}

/*
Damos rollback a transacao no final de cada teste
*/
func (ds *DatabaseSuite) TearDownTest() {
	err := ds.tx.Rollback()
	ds.NoError(err)
}

/*
Testamos se a connexão a DB está a ser feita corretamente
*/
func (ds *DatabaseSuite) TestConnectionToDB() {

	err := ds.db.Ping()
	ds.Require().NoError(err)
}

/*
Testamos o SaveScan, confirmando que a chamada da função SaveScan nao devolve erro, verificando atraves de um select que os dados
inseridos foram os mock, e confirmando que tanto o payload e o errors, estao corretos para cada caso
*/
func (ds *DatabaseSuite) TestSaveScan() {

	var scans []scanner.IpScanned //Problema publico?
	var scan []scanner.ScanJSON   //Este slice vai conter apenas os 2 scans MOCK

	err := scanner.SaveScan(ds.tx, ds.ctx, *ds.scan1, true)
	ds.Require().NoError(err)

	err = scanner.SaveScan(ds.tx, ds.ctx, *ds.scan2, false)
	ds.Require().NoError(err)

	err = ds.tx.NewSelect().Model(&scans).Scan(ds.ctx)
	ds.Require().NoError(err)

	ds.Require().Equal(len(scans), 2)

	secondLastIndex := len(scans) - 2

	for i := secondLastIndex; i < len(scans); i++ {

		scan = append(scan, scanner.ScanJSON{
			IP:         scans[i].Ip,
			PORT:       scans[i].Port,
			PROTOCOL:   scans[i].Protocol,
			PAYLOAD: 	scans[i].Payload,
			SCANNED_AT: scans[i].Scanned_at,
		})
	}

	//Testa para verificar se o insert foi feito
	ds.Require().NotEmpty(scan)

	//Testa SCAN1
	ds.Assert().Equal(scan[0], *ds.scan1) //Testa para verificar que o estamos a testar é de facto o scan1 (mock)

	ds.Assert().Equal([]byte("Hello I'm a Payload"), scans[secondLastIndex].Payload) //Testa o payload correto para serving == true

	ds.Assert().Equal(false, scans[secondLastIndex].Errors) //Testa para ver se errors é inserido corretamente -> !serving

	//Testa SCAN2
	ds.Assert().Equal(scan[1], *ds.scan2)

	ds.Assert().Equal([]byte(nil), scans[secondLastIndex+1].Payload)

	ds.Assert().Equal(true, scans[secondLastIndex+1].Errors)
}

func TestDatabaseSuite(t *testing.T) {

	suite.Run(t, new(DatabaseSuite))
}
