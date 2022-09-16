package main

import (
	"fmt"
	"github.com/apulisai/sdk/go-utils/aeds"
	aedsimpl "github.com/apulisai/sdk/go-utils/aeds/impl"
	. "github.com/apulisai/sdk/go-utils/test/aeds/common"
	"time"
)

func main() {
	Alive = 60 * time.Second
	pubOpts := GetDefaultPubOpts()
	pubOpts.Queue = GetDefaultQueue()

	client, err := aedsimpl.Open(GetDefaultOpts())
	if err != nil {
		Pln("aedsimpl.Open err: %v", err)
		return
	}
	defer client.Drain()

	err = client.RemoveQueue(Queue)
	if err != nil {
		Pln("client.RemoveQueue err: %v", err)
		return
	}

	publisher, err := groupStreamPub(client, pubOpts)
	if err != nil {
		Pln("pub err: %v", err)
		return
	}
	defer publisher.Close()

	subs := make([]aeds.Subscriber, 0)
	defer func() {
		if len(subs) == 0 {
			return
		}
		for _, item := range subs {
			item.Drain()
		}
	}()
	for i := 0; i < 5; i++ {
		subOpts := GetDefaultStreamSubOpts()
		subOpts.Queue = GetSubQueue()
		subOpts.WorkGroup = "demo"
		subscriber, err := groupStreamSub(client, subOpts, fmt.Sprintf("demo-%d", i))
		if err != nil {
			Pln("sub err: %v", err)
			return
		}
		subs = append(subs, subscriber)
	}

	for i := 1; i <= 200; i++ {
		pubAck := publisher.UserPub(Topic, TestData(i))
		Pln("publisher.UserPub resp: %+v", pubAck.Sequence())
		time.Sleep(Period)
	}

	time.Sleep(Alive)
}

func groupStreamPub(client aeds.EventBusClient, pubOpts *aeds.PublisherOptions) (aeds.Publisher, error) {
	publisher, err := client.CreatePublisher(pubOpts)
	if err != nil {
		Pln("client.CreatePublisher err: %v", err)
		return nil, err
	}
	return publisher, nil
}

func groupStreamSub(client aeds.EventBusClient, subOpts *aeds.SubscriberOptions, subName string) (aeds.Subscriber, error) {
	count := 0
	subscriber, err := client.CreateSubscriber(func(msg aeds.Msg) (aeds.EventHandleResult, *aeds.Event) {
		count++
		event := msg.Event()
		data, err := msg.EventData()
		if err != nil {
			Pln("%s msg.EventData err: %v", subName, err)
			return aeds.EVENT_HANDLE_SUCCESS, nil
		}
		Pln("%s receive: %d msgs, data: %+v", subName, count, data)
		return aeds.EVENT_HANDLE_SUCCESS, event
	}, subOpts)
	if err != nil {
		Pln("client.CreateSubscriber err: %v", err)
		return nil, err
	}
	return subscriber, nil
}
