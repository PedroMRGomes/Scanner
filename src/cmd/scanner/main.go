package main

import (
	"context"
	"log"
	"os"
	"scanner/cmd/scanner/command"
)

func main() {
	cmd := command.Command()
	
	if err := cmd.Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}
}