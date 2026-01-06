package main

import (
	"log"

	"github.com/haykhovhannisyan/mini-non-custodial-evm-wallet/internal/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		log.Fatal(err)
	}
}
