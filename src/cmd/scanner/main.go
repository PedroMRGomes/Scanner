package main

import (
	"honeyshare-scanner"
)

func main() {
	ipRange := "51.38.148.0/24"
	//portSet := []string{"80", "8000", "8080", "9000"} // HTTP
	portSet := []string{"443"} // HTTPS
	protocol := "HTTPS"        // "HTTP" ou "HTTPS"

	scanner.Scan(ipRange, portSet, protocol)
}