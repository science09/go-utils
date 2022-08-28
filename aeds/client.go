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
	 //indicate sdk to forget it and add to pending ack queue,and user will deal with ack asynchronously in future
	 EVENT_HANDLE_ASYNC   EventHandleResult = 2
)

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
}
// a virtual channel can publish any message within
type Publisher interface {
	 //previously options set
	 Options() PublisherOptions
	 //synchronous  publish
	 Publish(topic string,event*Event) error
	 //asynchronous publish
	 PublishAsync(topic string,event*Event,callback PubCallback)
	 //synchronous request
	 Request(topic string,event*Event,timeout time.Duration)(*Event,error)
	 //asynchronous request
	 RequestAsync(topic string,event*Event,timeout time.Duration,callback RequestCallback)
}

type Subscriber interface {
	 //installed topic listener
	 Topic()   string
	 //previously options set
	 Options() SubscriberOptions
	 //gracefully shutdown subscriber
	 Drain()
	 //unsubscribe immediately
	 Close()
}

type PullSubscriber interface {
	 //common subscriber interface
	 Subscriber
	 //fetch event manually , and do ack asynchronously
	 FetchEvent(timeout time.Duration)(Msg,error)
}

type PubCallback func(*Event,error)
type RequestCallback func(request*Event,reply*Event,err error)

type EventHandler interface {
	 //user event handler: automatic do ack according to handle result
	 //if receive a need reply event , return optional event will be used as the reply event .
	 HandleEvent(msg Msg) (EventHandleResult,*Event)
	 //user event data decoder
	 Decode(event*Event)(interface{},error)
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
	 //[experiment] user asynchronously reply , according to received message context
	 Reply(*Event) error
	 //indicate the request need a reply event
	 NeedReply() bool
	 //if event handler provide decode functionality,integrate here
	 EventData()(interface{},error)
}

