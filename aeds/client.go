package aeds

import "time"

/*
         An event-bus client is a long connection to a specified message-system server address with options as needed ,
   then users can publish message directly over this connection and create pull/push subscribers to handle personal events .
*/

type EventHandleResult int

const (
	 //indicate sdk to do ack automatically
	 EVENT_HANDLE_SUCCESS EventHandleResult = 0
	 //indicate sdk to do nack automatically (event error, should not send again)
	 EVENT_HANDLE_NACK    EventHandleResult = 1
	 //indicate sdk to forget it and add to pending ack workGroup,and user will deal with ack asynchronously in future
	 EVENT_HANDLE_ASYNC   EventHandleResult = 2
	 //indicate MQ server should requeue this event
	 EVENT_HANDLE_INPROGRESS EventHandleResult = 3
)

type UserPubOpt func(*Event)

type EventBusClient interface {
	//gracefully shutdown connection
	Drain() error
	//shutdown connection immediately
	Close() error
	//create publisher
	CreatePublisher(options*PublisherOptions)(Publisher,error)
	//create subscriber
	CreateSubscriber(handler EventHandler,options*SubscriberOptions)(Subscriber,error)
	//create pull subscriber
	CreatePullSubscriber(options*SubscriberOptions)(PullSubscriber,error)
	//layer MQ based driver name
	DriverName()
	//remove queue and all its associate consumers
	RemoveQueue(queue string) error
}

// a virtual channel can publish any message within
type Publisher interface {
	 //previously options set
	 Options() PublisherOptions
	 //synchronous  publish
	 Publish(topic string,event*Event) PubAck
	 //asynchronous publish
	 PublishAsync(topic string,event*Event,callback PubCallback)
	 //synchronous request
	 Request(topic string,event*Event,timeout time.Duration)(*Event,error)
	 //asynchronous request
	 RequestAsync(topic string,event*Event,timeout time.Duration,callback RequestCallback)
	 //when no need used ,close this publish channel
	 Close()
	 //if set encoder options , user data can be published directly without deal with internal Event structure
	 UserPub(topic string,data interface{},opts...UserPubOpt) PubAck
	 //publish user data directly
	 UserPubAsync(topic string,data interface{},callback UserPubCallback,opts...UserPubOpt)
}
// binding to a specific queue or stream
type Subscriber interface {
	 //installed topic listener
	 Topic()   string
	 //previously options set
	 Options() SubscriberOptions
	 //gracefully shutdown subscriber
	 Drain()
	 //unsubscribe immediately
	 Close()
	 //real-time queue/stream info from server
	 RTState() (*RetentionState,error)
}

type PullSubscriber interface {
	 //common subscriber interface
	 Subscriber
	 //fetch event manually , and do ack asynchronously
	 FetchEvent(batch int , timeout time.Duration)([]Msg,error)
	 //retrieve a channel which can be intergrated into caller's thread
	 EventChannel()<-chan Msg
}

type EventDataCodec interface {
	 //user event data encoder,encode user data as bytes in event and set contenttype and schema optionally
	 Encode(data interface{},event*Event) error
	 //user event data decoder,create user data from event bytes,may use its contenttype and schema optionally
	 Decode(event*Event)(interface{},error)
}

type PubCallback func(ack PubAck)
type RequestCallback func(request*Event,reply*Event,err error)
type UserPubCallback func(topic string,data interface{},ack PubAck)
//user event handler: automatically do ack according to handle result
//if receive a need reply event , return optional event will be used as the reply event .
type EventHandler func(msg Msg)(EventHandleResult,*Event)

//represent a publish result
type PubAck interface {
	 //event position stored by server
	 Sequence()uint64
	 //is duplicate event
	 Duplicate()bool
	 //original request pub event
	 Event()*Event
	 //no error occur if nil
	 Error() error
}

// msg is a abstract low level context which you can do manual reply ,ack or other operations asynchronously
type Msg interface {
	 //convinent wrapper to fetch topic from Event
	 Topic() string
	 //get event data transfer
	 Event() *Event
	 //user asynchronously ack
	 Ack()  error
	 //user asynchronously nack,tell the MQ server to discard the event
	 NAck() error
	 //user busy , should retry workGroup event next time
	 InProgress()error
	 //[experiment] user asynchronously reply , according to received message context
	 Reply(*Event) error
	 //[experiment] indicate the request need a reply event
	 NeedReply() bool
	 //if subscriber options provide decoder , u can fetch user event data directly here
	 EventData()(interface{},error)
	 //event timestamp from server
	 Timestamp()time.Time
	 //event position identified by server, can be used to start consumer with
	 Sequence()uint64
}

func UserPubEventId(id string) UserPubOpt{
     return func(event *Event) {
	     event.ID = id
     }
}
func UserPubEventTime(t time.Time)UserPubOpt{
	 return func(event*Event){
	 	event.Time=t
	 }
}
func UserPubEventSubject(subject string)UserPubOpt{
	 return func(event*Event){
	 	event.Subject=subject
	 }
}
