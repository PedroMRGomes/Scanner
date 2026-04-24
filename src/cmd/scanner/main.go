package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"scanner"
	"scanner/settings"
	"slices"
	"strings"

	"github.com/urfave/cli/v3"
)

func main() {
	cmd := &cli.Command{
		Name:  "scanner",
		Usage: "Scan an IP range with HTTP or HTTPS protocols on the desired ports",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			firstArg := cmd.Args().Get(0)  //Gets the first argument of the command
			secondArg := cmd.Args().Get(1) //Gets the second argument of the command
			portset := []string{}
			ctx = context.Background()
			db, _ := scanner.ConnectToDB(fmt.Sprintf("postgres://%s:%s@%s/%s?%s", settings.DATABASE_USER, settings.DATABASE_PASS, settings.DATABASE_HOST, settings.DATABASE_NAME, settings.DATABASE_SSL))

			// Se o comando tiver a virgula quer dizer que no primeiro argumento recebemos mais que um PROTOCOLO:PORTA
			if strings.Contains(firstArg, ",") {

				allProtocolAndPort := strings.Split(firstArg, ",")

				// itera sobre todos os conjuntos de protocolo:porta
				for i := 0; i < len(allProtocolAndPort); i++ {

					currentProtocolAndPortNotParsed := strings.Split(allProtocolAndPort[i], " ")
					currentProtocolAndPort := strings.Split(currentProtocolAndPortNotParsed[0], ":")

					protocol := currentProtocolAndPort[0]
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

					scanner.Scan(db, ctx, secondArg, portset, protocol)
					portset = slices.Delete(portset, 0, len(portset))
				}
			} else {

				protocolAndPort := strings.Split(firstArg, ":")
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

				scanner.Scan(db, ctx, secondArg, portset, protocol)
			}
			return nil
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}
}
