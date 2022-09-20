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
	pubOpts.Queue = GetDefaultQueue()
	subOpts := GetDefaultStreamSubOpts()
	subOpts.Queue = GetSubQueue()
	//subOpts.DeliverLast()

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

	publisher, err := streamPullPubChan(client, pubOpts)
	if err != nil {
		Pln("streamPub err: %v", err)
		return
	}
	defer publisher.Close()

	for i := 0; i < 10; i++ {
		pubAck := publisher.UserPub(Topic, TestData(i))
		Pln("publisher.UserPub resp: %+v", pubAck.Sequence())
		time.Sleep(Period)
	}

	subscriber, err := streamPullSubChan(client, subOpts)
	if err != nil {
		Pln("streamSub err: %v", err)
		return
	}
	defer subscriber.Drain()

	msgCh := subscriber.EventChannel()
	go func() {
		for {
			msg := <-msgCh
			eventData, _ := msg.EventData()
			Pln("msg: %v", eventData)
		}
	}()

	for i := 0; i < 10; i++ {
		msgs, err := subscriber.FetchEvent(1, 2*time.Second)
		if err != nil {
			Pln("subscriber.FetchEvent err: %v", err)
			continue
		}
		msg := msgs[0]
		event := msg.Event()
		data, err := msg.EventData()
		if err != nil {
			Pln("msg.EventData err: %v", err)
		}
		m := data.(map[string]interface{})
		Pln("sequence: %d,data: %+v", msg.Sequence(), m)
		m["resp"] = "嘿嘿"
		bytes, err := json.Marshal(m)
		if err != nil {
			Pln("json.Marshal err: %v", err)
			continue
		}
		event.Data = bytes
		err = msg.Ack()
		if err != nil {
			Pln("msg.Ack err: %v", err)
			continue
		}
		err = msg.Reply(event)
		if err != nil {
			Pln("msg.Reply err: %v", err)
			continue
		}
	}

	//time.Sleep(Alive)
}

func streamPullPubChan(client aeds.EventBusClient, pubOpts *aeds.PublisherOptions) (aeds.Publisher, error) {
	publisher, err := client.CreatePublisher(pubOpts)
	if err != nil {
		Pln("client.CreatePublisher err: %v", err)
		return nil, err
	}
	return publisher, nil
}

func streamPullSubChan(client aeds.EventBusClient, subOpts *aeds.SubscriberOptions) (aeds.PullSubscriber, error) {
	var subscriber aeds.PullSubscriber
	subscriber, err := client.CreatePullSubscriber(subOpts)
	if err != nil {
		Pln("client.CreatePullSubscriber err: %v", err)
		return nil, err
	}
	return subscriber, err
}
