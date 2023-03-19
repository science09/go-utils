package aeds

import "time"

/*
         An event-bus client is a long connection to a specified message-system server address with options as needed ,
   then users can publish message directly over this connection and create pull/push subscribers to handle personal events .
*/

type EventHandleResult int

const (
	// EVENT_HANDLE_SUCCESS indicate sdk to do ack automatically
	EVENT_HANDLE_SUCCESS EventHandleResult = 0
	// EVENT_HANDLE_NACK indicate sdk to do nack automatically which indicate mq can skip and proceed to next msg, may requeue it later
	EVENT_HANDLE_NACK EventHandleResult = 1
	// EVENT_HANDLE_ASYNC indicate sdk to forget it and add to pending ack WorkGroup,and user will deal with ack asynchronously in future
	EVENT_HANDLE_ASYNC EventHandleResult = 2
	// EVENT_HANDLE_INPROGRESS indicate MQ server should delay and redelivery this message again
	EVENT_HANDLE_INPROGRESS EventHandleResult = 3
	// EVENT_HANDLE_REJECT indicte MQ server never delivery this message again
	EVENT_HANDLE_REJECT EventHandleResult = 4
)

type UserPubOpt func(*Event)

type EventBusClient interface {
	// Drain gracefully shutdown connection
	Drain() error
	// Close shutdown connection immediately
	Close() error
	// CreatePublisher create a publisher
	CreatePublisher(options *PublisherOptions) (Publisher, error)
	// CreateSubscriber create subscriber
	CreateSubscriber(handler EventHandler, options *SubscriberOptions) (Subscriber, error)
	// CreatePullSubscriber create pull subscriber, Attention: workGroup not supported here
	CreatePullSubscriber(options *SubscriberOptions) (PullSubscriber, error)
	// CreatePullChanSubscriber create pull chan subscriber, Attention: workGroup not supported here
	CreatePullChanSubscriber(options *SubscriberOptions) (PullChanSubscriber, error)
	// CreateChanSubscriber create a chan subscriber with pendingMsgs, pendingMsgs defined chan capacity
	CreateChanSubscriber(pendingMsgs int, options *SubscriberOptions) (ChanSubscriber, error)
	// DriverName layer MQ based driver name
	DriverName() string
	// RemoveQueue remove queue and all its associate consumers
	RemoveQueue(queue string) error
	// GetQueueInfo return  stream info ,if MQ driver name is nats,the return value cant Unmarshal to *nats.StreamInfo
	GetQueueInfo(queue string) (string, error)
	//DeleteQueueMsg delete one message in queue
	DeleteQueueMsg(queue string, seq uint64) error
}

// Publisher a virtual channel can publish any message within
type Publisher interface {
	// Options previously options set
	Options() PublisherOptions
	// Publish synchronous  publish
	Publish(topic string, event *Event) PubAck
	// PublishAsync asynchronous publish
	PublishAsync(topic string, event *Event, callback PubCallback)
	// Request synchronous request
	Request(topic string, event *Event, timeout time.Duration) (*Event, error)
	// RequestAsync asynchronous request
	RequestAsync(topic string, event *Event, timeout time.Duration, callback RequestCallback)
	// Close when no need used ,close this publish channel
	Close()
	// UserPub if set encoder options , user data can be published directly without deal with internal Event structure
	UserPub(topic string, data interface{}, opts ...UserPubOpt) PubAck
	// UserPubAsync publish user data directly
	UserPubAsync(topic string, data interface{}, callback UserPubCallback, opts ...UserPubOpt)
}

// Subscriber binding to a specific queue or stream
type Subscriber interface {
	// Topic installed Topic listener
	Topic() string
	// Options previously options set
	Options() SubscriberOptions
	// Drain gracefully shutdown subscriber
	Drain()
	// Close unsubscribe immediately
	Close()
	// RTState real-time queue/stream info from server
	RTState() (*RetentionState, error)
}

type PullSubscriber interface {
	// Subscriber common subscriber interface
	Subscriber
	// FetchEvent fetch event manually , and do ack asynchronously
	FetchEvent(batch int, timeout time.Duration) ([]Msg, error)
}

type PullChanSubscriber interface {
	// Subscriber common subscriber interface
	Subscriber
	// FetchEvent fetch next event manually, and do ack asynchronously
	FetchEvent(timeout time.Duration) (Msg, error)
	// EventChannel retrieve a channel which can be intergrated into caller's thread
	EventChannel() <-chan Msg
}

type ChanSubscriber interface {
	// Subscriber common subscriber interface
	Subscriber
	// NextMsg fetch next event manually, and do ack asynchronously
	NextMsg(timeout time.Duration) (Msg, error)
	// EventChannel retrieve a channel which can be intergrated into caller's thread
	EventChannel() <-chan Msg
}

// EventDataCodec user event encode/decode
type EventDataCodec interface {
	// Encode user event data encoder,encode user data as bytes in event and set contenttype and schema optionally
	Encode(data interface{}, event *Event) error
	// Decode user event data decoder,create user data from event bytes,may use its contenttype and schema optionally
	Decode(event *Event) (interface{}, error)
}

type PubCallback func(ack PubAck)
type RequestCallback func(request *Event, reply *Event, err error)
type UserPubCallback func(topic string, data interface{}, ack PubAck)

// user event Handler: automatically do ack according to handle result
// if receive a need reply event , return optional event will be used as the reply event .
type EventHandler func(msg Msg) (EventHandleResult, *Event)

// represent a publish result
type PubAck interface {
	// Sequence event position stored by server
	Sequence() uint64
	// Duplicate is duplicate event
	Duplicate() bool
	// Event original request pub event
	Event() *Event
	// Error no error occur if nil
	Error() error
}

// Msg  is an abstract low level context which you can do manual reply ,ack or other operations asynchronously
type Msg interface {
	// Topic convinent wrapper to fetch topic from event
	Topic() string
	// id set from client sdk
	Id() string
	// Event get event data transfer
	Event() *Event
	// Ack user asynchronously ack
	Ack() error
	// NAck user asynchronously nack,tell the MQ server to temporary jump to next msg and requeue later
	NAck() error
	//@TODO: tell MQ server never delivery this msg again , something dead letter queue
	Reject() error
	// InProgress user busy , should retry workGroup event next time
	InProgress() error
	// Reply [experiment] user asynchronously reply , according to received message context
	Reply(*Event) error
	// NeedReply [experiment] indicate the request need a reply event
	NeedReply() bool
	// EventData if subscriber options provide decoder , u can fetch user event data directly here
	EventData() (interface{}, error)
	// Timestamp event timestamp from server
	Timestamp() time.Time
	// Sequence event position identified by server, can be used to start consumer with
	Sequence() uint64
}

func UserPubEventId(id string) UserPubOpt {
	return func(event *Event) {
		event.ID = id
	}
}
func UserPubEventTime(t time.Time) UserPubOpt {
	return func(event *Event) {
		event.Time = t
	}
}
func UserPubEventSubject(subject string) UserPubOpt {
	return func(event *Event) {
		event.Subject = subject
	}
}
func UserPubEventSource(source string) UserPubOpt {
	return func(event *Event) {
		event.Source = source
	}
}
