package aeds

import (
	"github.com/apulisai/sdk/go-utils/aeds/nats"
	"github.com/apulisai/sdk/go-utils/aeds/rabbitmq"
)

func Open(options *Options)(EventBusClient,error){

	 switch options.Driver{
	    case AEDS_DRIVER_NATS:     return nats.Open(options)
	    case AEDS_DRIVER_RABBITMQ: return rabbitmq.Open(options)
	    default: return nil,ErrNotImplement
	 }
}


func init(){

}
