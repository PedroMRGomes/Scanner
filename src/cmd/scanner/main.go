package main

import (
	"scanner"
)

type NetMock() struct {
	mock.Mock
}

func (n *NetMock) DialTimeout(protocol, address string) (*net.Connection, error) {
	return nil, nil
}

func main() {
	ipRange := "51.38.148.0/24"
	//portSet := []string{"80", "8000", "8080", "9000"} // HTTP
	portSet := []string{"443"} // HTTPS
	protocol := "HTTPS"        // "HTTP" ou "HTTPS"

	database := NewDatabase()
	netOperations := scannner.NewNetOperations()
	scanner.Scan(database, netOperations, ipRange, portSet, protocol)
}
