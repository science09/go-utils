package main

import (
	"github.com/apulisai/sdk/go-utils/broker/nats/base"
)

func main() {
	server := base.NatsServer()
	defer base.CloseServer(server)
	server.WaitForShutdown()
}
