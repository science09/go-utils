package main

import (
	"encoding/json"
	"fmt"
	"github.com/apulisai/sdk/go-utils/aeds"
	aedsimpl "github.com/apulisai/sdk/go-utils/aeds/impl"
	. "github.com/apulisai/sdk/go-utils/test/aeds/common"
	"log"
	"time"
)

func main() {
	Alive = 20 * time.Second
	pubOpts := GetDefaultPubOpts()
	pubOpts.Queue = GetDefaultQueue()
	subOpts := GetDefaultStreamSubOpts()
	subOpts.Queue = GetSubQueue()

	client, err := aedsimpl.Open(GetDefaultOpts())
	if err != nil {
		Pln("aedsimpl.Open err: %v", err)
		return
	}
	defer client.Drain()

	err = client.RemoveQueue(Queue)
	if err != nil && !aeds.ErrIsStreamNotFound(err) {
		Pln("client.RemoveQueue err: %v", err)
		return
	}

	publisher, err := streamPub(client, pubOpts)
	if err != nil {
		Pln("streamPub err: %v", err)
		return
	}
	defer publisher.Close()

	subscriber, err := streamSub(client, subOpts)
	if err != nil {
		Pln("streamSub err: %v", err)
		return
	}
	defer subscriber.Drain()

	for i := 0; i < 10; i++ {
		pubAck := publisher.UserPub(Topic, TestData(i))
		if err := pubAck.Error(); err != nil {
			if aeds.ErrIsStreamCannotWrite(err) {
				Pln("pub message failed :%v", err.Error())
			} else {
				log.Fatalf("pub message failed :%v", err.Error())
			}

		}
		Pln("publisher.UserPub resp: %+v", pubAck.Sequence())
		time.Sleep(Period)
	}

	subscriber1, err := streamSub(client, subOpts)
	if err != nil {
		Pln("streamSub err: %v", err)
		return
	}
	defer subscriber1.Drain()
	time.Sleep(Alive)
}

func streamPub(client aeds.EventBusClient, pubOpts *aeds.PublisherOptions) (aeds.Publisher, error) {
	publisher, err := client.CreatePublisher(pubOpts)
	if err != nil {
		Pln("client.CreatePublisher err: %v", err)
		return nil, err
	}
	return publisher, nil
}

func streamSub(client aeds.EventBusClient, subOpts *aeds.SubscriberOptions) (aeds.Subscriber, error) {
	count := 0
	var subscriber aeds.Subscriber
	subscriber, err := client.CreateSubscriber(func(msg aeds.Msg) (aeds.EventHandleResult, *aeds.Event) {
		count++
		if count > 5 {
			fmt.Printf("stop sub")
			subscriber.Close()
			//msg.NAck()
			return aeds.EVENT_HANDLE_NACK, nil
		}
		event := msg.Event()
		data, err := msg.EventData()
		if err != nil {
			Pln("msg.EventData err: %v", err)
			//msg.Ack()
			return aeds.EVENT_HANDLE_SUCCESS, nil
		}
		m := data.(map[string]interface{})
		Pln("sequence: %d,data: %+v", msg.Sequence(), m)
		m["resp"] = "嘿嘿"
		bytes, err := json.Marshal(m)
		if err != nil {
			Pln("json.Marshal err: %v", err)
			//msg.Ack()
			return aeds.EVENT_HANDLE_SUCCESS, nil
		}
		event.Data = bytes
		//msg.Ack()
		return aeds.EVENT_HANDLE_SUCCESS, event
	}, subOpts)
	if err != nil {
		Pln("client.CreateSubscriber err: %v", err)
		return nil, err
	}
	return subscriber, err
}
