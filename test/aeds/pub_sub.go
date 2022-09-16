package main

import (
	"github.com/apulisai/sdk/go-utils/aeds"
	aedsimpl "github.com/apulisai/sdk/go-utils/aeds/impl"
	. "github.com/apulisai/sdk/go-utils/test/aeds/common"
	"time"
)

func main() {
	Alive = 20 * time.Second
	pubOpts := GetDefaultPubOpts()
	subOpts := GetDefaultSubOpts()

	client, err := aedsimpl.Open(GetDefaultOpts())
	if err != nil {
		Pln("aedsimpl.Open err: %v", err)
		return
	}
	defer client.Drain()

	publisher, err := pub(client, pubOpts)
	if err != nil {
		Pln("pub err: %v", err)
		return
	}
	defer publisher.Close()

	subscriber, err := sub(client, subOpts)
	if err != nil {
		Pln("sub err: %v", err)
		return
	}
	defer subscriber.Drain()

	for i := 0; i < 2; i++ {
		pubAck := publisher.UserPub(Topic, TestData(i))
		Pln("publisher.UserPub resp: %+v", pubAck.Sequence())
		time.Sleep(Period)
	}

	time.Sleep(Alive)
}

func pub(client aeds.EventBusClient, pubOpts *aeds.PublisherOptions) (aeds.Publisher, error) {
	publisher, err := client.CreatePublisher(pubOpts)
	if err != nil {
		Pln("client.CreatePublisher err: %v", err)
		return nil, err
	}
	return publisher, nil
}

func sub(client aeds.EventBusClient, subOpts *aeds.SubscriberOptions) (aeds.Subscriber, error) {
	subscriber, err := client.CreateSubscriber(nil, subOpts)
	if err != nil {
		Pln("client.CreateSubscriber err: %v", err)
		return nil, err
	}
	return subscriber, nil
}
