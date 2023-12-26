package main

import (
	"github.com/apulisai/sdk/go-utils/broker/nats/base"
	"testing"
)

func main() {
	server := base.NatsServer()
	defer base.CloseServer(server)
	base.StreamTest()
}

func TestPubSub(t *testing.T) {
	server := base.NatsServer()
	defer base.CloseServer(server)
	base.StreamTest()
}
