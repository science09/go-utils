package aedsimpl

import (
	"github.com/apulisai/sdk/go-utils/aeds"
	"github.com/apulisai/sdk/go-utils/aeds/nats"
	"github.com/apulisai/sdk/go-utils/aeds/rabbitmq"
)
func Open(options *aeds.Options)(aeds.EventBusClient,error){

	 switch options.Driver{
	    case aeds.AEDS_DRIVER_NATS:     return nats.Open(options)
	    case aeds.AEDS_DRIVER_RABBITMQ: return rabbitmq.Open(options)
	    default: return nil, aeds.ErrNotImplement
	 }
}
