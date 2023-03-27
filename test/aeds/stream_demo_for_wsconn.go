package main

import (
	"fmt"
	"github.com/apulisai/sdk/go-utils/aeds"
	aedsimpl "github.com/apulisai/sdk/go-utils/aeds/impl"
	"strconv"
	"time"
)

func main() {
	adOption := &aeds.Options{
		EventBusDialer: aeds.EventBusDialer{
			Auth:    aeds.AEDS_AUTH_NONE,
			Connect: "nats://39.108.89.58:4222",
			Driver:  aeds.AEDS_DRIVER_NATS,
			SslMode: "",
		},
		LogLevel: aeds.Trace,
		Timeout:  2 * time.Second,
	}

	client, err := aedsimpl.Open(adOption)
	if err != nil {
		fmt.Println(fmt.Sprintf("aedsimpl.Open err: %v", err))
		return
	}
	defer client.Drain()
	err = client.RemoveQueue("demo")
	if err != nil {
		fmt.Println("client.RemoveQueue err=", err)
	}
	pubOpts := &aeds.PublisherOptions{
		Source:     "demoSrc",
		DisableAck: false,
		AckWait:    300 * time.Millisecond,
	}
	pubOpts.Queue = &aeds.RetentionPolicy{
		QueuePolicy: aeds.AEDS_QUEUE_POLICY_REPLACE,
		MaxAge:      1 * time.Hour,
		Retention:   aeds.AEDS_RETENTION_LIMITS,
		QueueName:   "demo",
		BindTopics:  []string{"demo.>"},
		Persist:     aeds.AEDS_RETENTION_PERSIST_FILE,
	}
	publisher, err := client.CreatePublisher(pubOpts)
	if err != nil {
		fmt.Println(fmt.Sprintf("client.CreatePublisher err: %v", err))
	}
	defer publisher.Close()
	for i := 0; i < 20; i++ {
		msg := "this is msg" + strconv.Itoa(i)
		puback := publisher.Publish("demo.test.1", &aeds.Event{Data: []byte(msg), AEDSEventMeta: "userIds:user01;groups:group1"})
		if puback.Error() != nil {
			fmt.Println("publisher.Publish err=", err)
		} else {
			fmt.Println("publisher.Publish ack.seq=", puback.Sequence())
		}
	}
	////////////////////
	time.Sleep(5 * time.Second)
	////////////////////////////
	subOpts := &aeds.SubscriberOptions{
		Topic:   "demo.test.1",
		AutoAck: true,
	}
	subOpts.Queue = &aeds.RetentionPolicy{
		QueueName: "demo",
	}
	subOpts.SetStartBySequence(10)

	subscriber, err := client.CreateChanSubscriber(4, subOpts)
	if err != nil {
		fmt.Println(fmt.Sprintf("client.CreatePullSubscriber err: %v", err))
	}
	defer subscriber.Drain()
	for i := 0; i < 10; i++ {
		msg, err := subscriber.NextMsg(100 * time.Millisecond)
		if err != nil {
			fmt.Println(fmt.Sprintf("subscriber.NextMsg err: %v", err))
			continue
		}
		fmt.Println(fmt.Sprintf(" sub msg: %s,eventMeata %v", string(msg.Event().Data), msg.Event().AEDSEventMeta))
	}
	fmt.Println("ending******")

}
