package command

import (
	"context"
	"fmt"
	"scanner"
	"scanner/settings"
	"strings"

	"github.com/urfave/cli/v3"
)

type ScanRequest struct {
	Protocol string
	Ports []string
}

const UsageText = 
`
# PROTOCOL_PORT should look something like: 
	- One protocol 
		with one port 			-> http:80
		or multiple ports			-> http:80-90 (scans port 80 AND 90)

	- Multiple protocols 		-> http:80,https:443-444
	   also with one or multiple ports

# IPRANGE should be an IP Range like: 
	125.120.120.120/24

# Example of a scan on 125.120.120.120/30 using both http and https protocols
with ports 80 and 81 for http and port 443 for https

./scanner http:80-81,https:443 125.120.120.120/30
`

func Command() *cli.Command {
	cmd := &cli.Command{
		Name:  "scanner",
		Description: "Scan an IP range with intended protocols on the desired ports",
		Flags: []cli.Flag{
			// &cli.StringFlag{Name: "PROTOCOL:PORT", Usage: "ex: https:443-444 	-> Scans port 443 AND 444 with https protocol"},
			// &cli.StringFlag{Name: "IPRANGE", Usage: "ex: 195.100.100.100/24 	->  Scans all Ips on the given range"},
			&cli.StringFlag{Name: "help", Usage: "--help"},
		},
		ArgsUsage:   "PROTOCOL_PORT IPRANGE",
		Usage:       UsageText,
		Action: func(ctx context.Context, cmd *cli.Command) error {
			firstArg := cmd.Args().Get(0)  //Gets the first argument of the command
			network := cmd.Args().Get(1) //Gets the second argument of the command

			//Verifica se falta algum dos argumentos
		
			if network == "" || firstArg == "" {
				return fmt.Errorf("Protocol:Port should always precede the Ip Range! ex: http:90 195.100.100.100/24")
			}

			portset := []string{}
			ctx = context.Background()
			db, _ := scanner.ConnectToDB(fmt.Sprintf("postgres://%s:%s@%s/%s?%s", settings.DATABASE_USER, settings.DATABASE_PASS, settings.DATABASE_HOST, settings.DATABASE_NAME, settings.DATABASE_SSL))

			// Se o comando tiver a virgula quer dizer que no primeiro argumento recebemos mais que um PROTOCOLO:PORTA
			if strings.Contains(firstArg, ",") {

				requests := ParseComplexCommand(firstArg)

				for _, request := range requests {
					scanner.Scan(db, ctx, network, request.Ports, request.Protocol)
				}
				
			} else {

				portset, protocol := ParseSimpleCommand(firstArg, portset)

				scanner.Scan(db, ctx, network, portset, protocol)
			}
			return nil
		},
	}

	return cmd
}

func ParseSimpleCommand (input string, portset []string) ([]string, string) {

	protocolAndPort := strings.Split(input, ":")
	protocol := protocolAndPort[0]

	allPorts := strings.Split(protocolAndPort[1], "-")

	if len(allPorts) >= 2 {
		for j := 0; j < len(allPorts); j++ {
			port := allPorts[j]
			portset = append(portset, port)
		}
	} else {
		port := allPorts[0]
		portset = append(portset, port)
	}

	return portset, protocol
}

func ParseComplexCommand (input string) []ScanRequest {

	allProtocolAndPort := strings.Split(input, ",")
	var protocol string
	requests := []ScanRequest{}

	// itera sobre todos os conjuntos de protocolo:porta
	for i := 0; i < len(allProtocolAndPort); i++ {
		portset := []string{}

		currentProtocolAndPortNotParsed := strings.Split(allProtocolAndPort[i], " ")
		currentProtocolAndPort := strings.Split(currentProtocolAndPortNotParsed[0], ":")

		protocol = currentProtocolAndPort[0]
		allPorts := strings.Split(currentProtocolAndPort[1], "-")

		if len(allPorts) >= 2 {
			for j := 0; j < len(allPorts); j++ {
				port := allPorts[j]
				portset = append(portset, port)
			}
		} else {
			port := allPorts[0]
			portset = append(portset, port)
		}
		
		requests = append(requests, ScanRequest{
			Protocol: protocol,
			Ports: portset,
		})
	}

	return requests
}