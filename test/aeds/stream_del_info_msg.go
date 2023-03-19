package main

import (
	"encoding/json"
	"fmt"
	"github.com/apulisai/sdk/go-utils/aeds"
	aedsimpl "github.com/apulisai/sdk/go-utils/aeds/impl"
	"log"
	"time"
)

func Pln_dim(format string, a ...interface{}) {
	fmt.Println(fmt.Sprintf(format, a...))
}

var Topic_dim = "demo.test.1"
var BindTopics_dim = []string{"demo.>"}
var Queue_dim = "demo"
var Consumer_dim = "demo"
var Period_dim = 100 * time.Millisecond
var defaultEventHandler_dim = func(msg aeds.Msg) (aeds.EventHandleResult, *aeds.Event) {
	event := msg.Event()

	//Pln("event: %+v", event)
	Pln_dim("event timestamp: %v", event.Time)
	Pln_dim("msg timestamp: %v", msg.Timestamp())

	data, err := msg.EventData()
	if err != nil {
		Pln_dim("msg.EventData err: %v", err)
		return aeds.EVENT_HANDLE_SUCCESS, nil
	}
	Pln_dim("data: %+v", data)
	return aeds.EVENT_HANDLE_SUCCESS, event
}

func GetDefaultOpts_dim() *aeds.Options {
	return &aeds.Options{
		EventBusDialer: aeds.EventBusDialer{
			Auth:    aeds.AEDS_AUTH_NONE,
			Connect: "nats://39.108.89.58:4222",
			Driver:  aeds.AEDS_DRIVER_NATS,
			SslMode: "",
		},
		LogLevel: aeds.Trace,
		Timeout:  2 * time.Second,
	}
}
func GetDefaultPubOpts_dim() *aeds.PublisherOptions {
	return &aeds.PublisherOptions{
		Source:     "demoSrc",
		DisableAck: false,
		AckWait:    2 * time.Second,
	}
}
func GetDefaultQueue_dim() *aeds.RetentionPolicy {
	return &aeds.RetentionPolicy{
		QueuePolicy:  aeds.AEDS_QUEUE_POLICY_REPLACE,
		MaxAge:       24 * time.Hour,
		MaxBytes:     1024,
		MaxMsgs:      10,
		MaxMsgSize:   1024,
		Retention:    aeds.AEDS_RETENTION_LIMITS,
		Discard:      aeds.AEDS_RETENTION_DISCARD_NEW,
		DeDuplicate:  1 * time.Minute,
		QueueName:    Queue_dim,
		BindTopics:   BindTopics_dim,
		Persist:      aeds.AEDS_RETENTION_PERSIST_FILE,
		MaxConsumers: 1 << 6,
	}
}
func GetDefaultStreamSubOpts_dim() *aeds.SubscriberOptions {
	return &aeds.SubscriberOptions{
		Topic:         Topic_dim,
		ConsumerName:  Consumer_dim,
		DeliverPolicy: aeds.AEDS_CONSUMER_START_ALL,
		Handler:       defaultEventHandler_dim,
		AutoAck:       true,
	}
}
func GetSubQueue_dim() *aeds.RetentionPolicy {
	return &aeds.RetentionPolicy{
		QueueName: Queue_dim,
	}
}
func TestData_dim(index int) map[string]interface{} {
	return map[string]interface{}{
		"index":  index,
		"abaaba": "啊吧啊吧",
		"time":   time.Now(),
	}
}

// 三个接口的测试用例 GetQueueInfo,RemoveQueue,DeleteQueueMsg
func main() {
	client, err := aedsimpl.Open(GetDefaultOpts_dim())
	if err != nil {
		Pln_dim("aedsimpl.Open err: %v", err)
		return
	}
	defer client.Drain()

	info, err := client.GetQueueInfo(Queue_dim)
	if err != nil {
		fmt.Println("client.GetQueueInfo error=", err)
	} else {
		fmt.Println("client.GetQueueInfo=", info)
	}

	err = client.RemoveQueue(Queue_dim)
	if err != nil {
		fmt.Println("client.RemoveQueue error=", err)
	} else {
		fmt.Println("client.RemoveQueue success")
	}
	info, err = client.GetQueueInfo(Queue_dim)
	if err != nil {
		fmt.Println("client.GetQueueInfo error=", err)
	} else {
		fmt.Println("client.GetQueueInfo=", info)
	}
	////////////////////////////////////////////////////
	pubOpts := GetDefaultPubOpts_dim()
	pubOpts.Queue = GetDefaultQueue_dim()
	publisher, err := streamPub_dim(client, pubOpts)
	if err != nil {
		Pln_dim("streamPub err: %v", err)
		return
	}
	defer publisher.Close()
	//////////////////////////////////////////
	for i := 0; i < 3; i++ {
		pubAck := publisher.UserPub(Topic_dim, TestData_dim(i))
		if err := pubAck.Error(); err != nil {
			if aeds.ErrIsStreamCannotWrite(err) {
				Pln_dim("pub message failed :%v", err.Error())
			} else {
				log.Fatalf("pub message failed :%v", err.Error())
			}

		}
		Pln_dim("publisher.UserPub resp: %+v", pubAck.Sequence())
		time.Sleep(Period_dim)
	}
	/////////////////////////////////////////////
	info, err = client.GetQueueInfo(Queue_dim)
	if err != nil {
		fmt.Println("client.GetQueueInfo error=", err)
	} else {
		fmt.Println("client.GetQueueInfo=", info)
	}
	/////////////////////////////////////////////////
	err = client.DeleteQueueMsg(Queue_dim, 1)
	if err != nil {
		fmt.Println("client.DeleteQueueMsg error=", err)
	} else {
		fmt.Println("client.DeleteQueueMsg success")
	}
	//////////////////////////////////////
	subOpts := GetDefaultStreamSubOpts_dim()
	subOpts.Queue = GetSubQueue_dim()
	subscriber1, err := streamSub_dim(client, subOpts)
	if err != nil {
		Pln_dim("streamSub err: %v", err)
		return
	}
	defer subscriber1.Drain()
	time.Sleep(20 * time.Second)

}
func main1() {
	Alive := 20 * time.Second
	pubOpts := GetDefaultPubOpts_dim()
	pubOpts.Queue = GetDefaultQueue_dim()
	subOpts := GetDefaultStreamSubOpts_dim()
	subOpts.Queue = GetSubQueue_dim()

	client, err := aedsimpl.Open(GetDefaultOpts_dim())
	if err != nil {
		Pln_dim("aedsimpl.Open err: %v", err)
		return
	}
	defer client.Drain()

	err = client.RemoveQueue(Queue_dim)
	if err != nil && !aeds.ErrIsStreamNotFound(err) {
		Pln_dim("client.RemoveQueue err: %v", err)
		return
	}

	publisher, err := streamPub_dim(client, pubOpts)
	if err != nil {
		Pln_dim("streamPub err: %v", err)
		return
	}
	defer publisher.Close()
	/*
		subscriber, err := streamSub_dim(client, subOpts)
		if err != nil {
			Pln_dim("streamSub err: %v", err)
			return
		}
		defer subscriber.Drain()*/

	for i := 0; i < 10; i++ {
		pubAck := publisher.UserPub(Topic_dim, TestData_dim(i))
		if err := pubAck.Error(); err != nil {
			if aeds.ErrIsStreamCannotWrite(err) {
				Pln_dim("pub message failed :%v", err.Error())
			} else {
				log.Fatalf("pub message failed :%v", err.Error())
			}

		}
		Pln_dim("publisher.UserPub resp: %+v", pubAck.Sequence())
		time.Sleep(Period_dim)
	}

	subscriber1, err := streamSub_dim(client, subOpts)
	if err != nil {
		Pln_dim("streamSub err: %v", err)
		return
	}
	defer subscriber1.Drain()
	time.Sleep(Alive)
}

func streamPub_dim(client aeds.EventBusClient, pubOpts *aeds.PublisherOptions) (aeds.Publisher, error) {
	publisher, err := client.CreatePublisher(pubOpts)
	if err != nil {
		Pln_dim("client.CreatePublisher err: %v", err)
		return nil, err
	}
	return publisher, nil
}

func streamSub_dim(client aeds.EventBusClient, subOpts *aeds.SubscriberOptions) (aeds.Subscriber, error) {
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
			Pln_dim("msg.EventData err: %v", err)
			//msg.Ack()
			return aeds.EVENT_HANDLE_SUCCESS, nil
		}
		m := data.(map[string]interface{})
		Pln_dim("sequence: %d,data: %+v", msg.Sequence(), m)
		m["resp"] = "嘿嘿"
		bytes, err := json.Marshal(m)
		if err != nil {
			Pln_dim("json.Marshal err: %v", err)
			//msg.Ack()
			return aeds.EVENT_HANDLE_SUCCESS, nil
		}
		event.Data = bytes
		//msg.Ack()
		return aeds.EVENT_HANDLE_SUCCESS, event
	}, subOpts)
	if err != nil {
		Pln_dim("client.CreateSubscriber err: %v", err)
		return nil, err
	}
	return subscriber, err
}
