package nats

import (
	"github.com/apulisai/sdk/go-utils/aeds"
	"github.com/nats-io/nats.go"
)

func translateWithAedsError(err error) error {
	switch err {
	case nats.ErrStreamNotFound:
		return aeds.ErrStreamNotFound
	default:
		return err
	}
}
