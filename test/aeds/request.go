package main

import (
	"encoding/json"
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

	publisher, err := req(client, pubOpts)
	if err != nil {
		Pln("pub err: %v", err)
		return
	}
	defer publisher.Close()

	subscriber, err := resp(client, subOpts)
	if err != nil {
		Pln("sub err: %v", err)
		return
	}
	defer subscriber.Drain()

	for i := 0; i < 100; i++ {
		data := TestData(i)
		bytes, _ := json.Marshal(data)
		event := &aeds.Event{
			Data: bytes,
		}
		respEvent, err := publisher.Request(Topic, event, 3*time.Second)
		if err != nil {
			Pln("publisher.Request err: %v", err)
			continue
		}

		Pln("publisher.Request resp: %s", respEvent.Data)
		time.Sleep(Period)
	}

	time.Sleep(Alive)
}

func req(client aeds.EventBusClient, pubOpts *aeds.PublisherOptions) (aeds.Publisher, error) {
	publisher, err := client.CreatePublisher(pubOpts)
	if err != nil {
		Pln("client.CreatePublisher err: %v", err)
		return nil, err
	}
	return publisher, nil
}

func resp(client aeds.EventBusClient, subOpts *aeds.SubscriberOptions) (aeds.Subscriber, error) {
	subscriber, err := client.CreateSubscriber(func(msg aeds.Msg) (aeds.EventHandleResult, *aeds.Event) {
		Pln("msg needReply: %t", msg.NeedReply())
		event := msg.Event()
		data, err := msg.EventData()
		if err != nil {
			Pln("msg.EventData err: %v", err)
			return aeds.EVENT_HANDLE_SUCCESS, nil
		}
		m := data.(map[string]interface{})
		Pln("sequence: %d,data: %+v", msg.Sequence(), m)
		m["resp"] = "嘿嘿"
		bytes, err := json.Marshal(m)
		if err != nil {
			Pln("json.Marshal err: %v", err)
			return aeds.EVENT_HANDLE_SUCCESS, nil
		}
		event.Data = bytes
		return aeds.EVENT_HANDLE_SUCCESS, event
	}, subOpts)
	if err != nil {
		Pln("client.CreateSubscriber err: %v", err)
		return nil, err
	}
	return subscriber, nil
}
