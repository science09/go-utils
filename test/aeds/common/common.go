package common

import (
	"fmt"
	. "github.com/apulisai/sdk/go-utils/aeds"
	"time"
)

var Topic = "demo.test.1"
var BindTopics = []string{"demo.>"}
var Queue = "demo"
var Consumer = "demo"
var Alive = time.Minute
var Period = 100 * time.Millisecond

var defaultEventHandler = func(msg Msg) (EventHandleResult, *Event) {
	event := msg.Event()
	//Pln("event: %+v", event)
	Pln("event timestamp: %v", event.Time)
	Pln("msg timestamp: %v", msg.Timestamp())

	data, err := msg.EventData()
	if err != nil {
		Pln("msg.EventData err: %v", err)
		return EVENT_HANDLE_SUCCESS, nil
	}
	Pln("data: %+v", data)
	return EVENT_HANDLE_SUCCESS, event
}

func GetTestData() map[string]interface{} {
	return map[string]interface{}{
		"index": "1111",
		"1":     "2",
		"test":  time.Now(),
	}
}

func TestData(index int) map[string]interface{} {
	return map[string]interface{}{
		"index":  index,
		"abaaba": "啊吧啊吧",
		"time":   time.Now(),
	}
}

func GetDefaultOpts() *Options {
	return &Options{
		EventBusDialer: EventBusDialer{
			Auth:    AEDS_AUTH_NONE,
			Connect: "nats://127.0.0.1:4222",
			Driver:  AEDS_DRIVER_NATS,
			SslMode: "",
		},
		LogLevel: Trace,
		Timeout:  2 * time.Second,
	}
}

func GetDefaultAuthOpts() *Options {
	return &Options{
		EventBusDialer: EventBusDialer{
			Auth:    AEDS_AUTH_USER_PWD,
			User:    "test",
			Secret:  "test",
			Connect: "nats://192.168.3.137:34222",
			Driver:  AEDS_DRIVER_NATS,
			SslMode: "",
		},
		Timeout: 2 * time.Second,
	}
}

func GetDefaultPubOpts() *PublisherOptions {
	return &PublisherOptions{
		Source:     "demoSrc",
		DisableAck: false,
		AckWait:    2 * time.Second,
	}
}

func GetDefaultQueue() *RetentionPolicy {
	return &RetentionPolicy{
		QueuePolicy:  AEDS_QUEUE_POLICY_STANDARD,
		MaxAge:       24 * time.Hour,
		MaxBytes:     1 << 20,
		MaxMsgs:      1 << 10,
		MaxMsgSize:   1 << 10,
		Retention:    AEDS_RETENTION_LIMITS,
		Discard:      AEDS_RETENTION_DISCARD_OLD,
		DeDuplicate:  1 * time.Minute,
		QueueName:    Queue,
		BindTopics:   BindTopics,
		Persist:      AEDS_RETENTION_PERSIST_FILE,
		MaxConsumers: 1 << 6,
	}
}

func GetSubQueue() *RetentionPolicy {
	return &RetentionPolicy{
		QueueName: Queue,
	}
}

func GetDefaultSubOpts() *SubscriberOptions {
	return &SubscriberOptions{
		Topic:   Topic,
		Handler: defaultEventHandler,
	}
}

func GetDefaultStreamSubOpts() *SubscriberOptions {
	return &SubscriberOptions{
		Topic:         Topic,
		ConsumerName:  Consumer,
		DeliverPolicy: AEDS_CONSUMER_START_ALL,
		Handler:       defaultEventHandler,
		AutoAck:       true,
	}
}

func Pln(format string, a ...interface{}) {
	fmt.Println(fmt.Sprintf(format, a...))
}
