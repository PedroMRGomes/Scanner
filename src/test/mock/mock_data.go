package mock

import (
	"fmt"
	"math/rand"
	"scanner"
	"time"

	"github.com/stretchr/testify/mock"
)

type MockScan struct {
	mock.Mock
}

//Esta função, juntamente com as definidas abaixo irá retornar o Mock Scan utiulizado nos testes
func (m *MockScan) GenMockScanJSON(serving bool) *scanner.ScanJSON {

	scan := &scanner.ScanJSON{}

	if serving == true {
		scan = &scanner.ScanJSON {
			IP: m.MakeMockIP(),
			PORT: m.MakeMockPort(),
			PROTOCOL: m.ChooseRandomProtocol(),
			PAYLOAD: m.MakeMockPayload(),
			SCANNED_AT: time.Now().UTC().Round(time.Second),
		}
	} else {
		scan = &scanner.ScanJSON {
			IP: m.MakeMockIP(),
			PORT: m.MakeMockPort(),
			PROTOCOL: m.ChooseRandomProtocol(),
			PAYLOAD: nil,
			SCANNED_AT: time.Now().UTC().Round(time.Second),
		}
	}

	return scan
}

/*
ESta função devolve um mock IP gerando octetos de 0 a 255
rand.Intn é exclusivo
*/
func (m *MockScan) MakeMockIP() string {

	firstOctet := rand.Intn(256)
	secondOctet := rand.Intn(256)
	thirdOctet := rand.Intn(256)
	fourthOctet := rand.Intn(256)

	return fmt.Sprintf("%d.%d.%d.%d", firstOctet, secondOctet, thirdOctet, fourthOctet)
}

/*
Esta função devolve uma mock Port, gerando um numero aleatorio para a mesma entre 0 e 65535
rand.Intn é exclusivo
*/
func (m *MockScan) MakeMockPort() string {
	
	port := rand.Intn(65536)

	for port == 0 {
		port = rand.Intn(65536)
	}

	return fmt.Sprintf("%d", port)
}

/*
Esta função devolve uma Mock Payload
*/
func (m *MockScan) MakeMockPayload() []byte {
	payloadString := "Hello I'm a Payload"

	return []byte(payloadString)
}

/*
Esta função devolve um protocolo que é HTTP ou HTTPS
proveniente de uma escolha aleatória
*/
func (m *MockScan) ChooseRandomProtocol() string {

	var protocol string
	randomNum := rand.Intn(2)

	switch randomNum {

	case 0:
		protocol = "HTTP"

	case 1:
		protocol = "HTTPS"
	}

	return protocol
}
