package test

import (
	"scanner/test/mock"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"
)

type MockScanSuite struct {
	suite.Suite

	ip			string
	port		string
	payload 	[]byte
	protocol	string
}

func (ds *MockScanSuite) TestMakeMockIp() {

	m := new(mock.MockScan)
	
	mockIP := m.MakeMockIP()

	ds.Require().IsType(ds.ip, mockIP)

	parts := strings.Split(mockIP, ".")
	ds.Require().Len(parts, 4)

	for _, part := range parts {
		n, err := strconv.Atoi(part)
		ds.Require().NoError(err)
		ds.Assert().GreaterOrEqual(n, 0)
		ds.Assert().LessOrEqual(n, 255)
	}
}

func (ds *MockScanSuite) TestMakeMockPort() {

	m := new(mock.MockScan)

	mockPort := m.MakeMockPort()

	ds.Require().IsType(ds.port, mockPort)

	n, err := strconv.Atoi(mockPort)
	ds.Require().NoError(err)
	ds.Assert().GreaterOrEqual(n, 1)
	ds.Assert().LessOrEqual(n, 65536)
}

func (ds *MockScanSuite) TestMakeMockPayload() {
	m := new(mock.MockScan)

	payload := m.MakeMockPayload()

	ds.Require().IsType(ds.payload, payload)
	ds.Require().Equal(ds.payload, []byte("Hello I'm a Payload"))
}

func (ds *MockScanSuite) TestChooseRandomProtocol() {

	m := new(mock.MockScan)

	protocol := m.ChooseRandomProtocol()

	ds.Require().NotEmpty(protocol)
	ds.Assert().Contains([]string{"HTTP", "HTTPS"}, protocol)
}

func TestMockScanSuite(t *testing.T) {

	suite.Run(t, new(DatabaseSuite))
}
