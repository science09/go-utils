package aeds


/*
         An event-bus client is a long connection to a specified message-system server address with options as needed ,
   then users can publish message directly over this connection and create pull/push subscribers to handle personal events .
*/

type EventHandleResult int

const (
	 EVENT_HANDLE_SUCCESS EventHandleResult = 0
	 //event error, should not send again
	 EVENT_HANDLE_NACK    EventHandleResult = 1
	 //will deal with ack asynchronously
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
	CreateSubscriber(topic string,options*SubscriberOptions)(Subscriber,error)
	Publish(topic string,   m *Event) error
	Subscribe(topic string, h Handler,  opts ...SubscriberOptions) (Subscriber, error)
}
// a virtual channel can publish any message within
type Publisher interface {

}

type Subscriber interface {

}

type EventHandler interface {
	 HandleEvent(msg Msg)
}

// Handler is used to process messages via a subscription of a topic.
// The handler is passed a publication interface which contains the
// message and optional Ack method to acknowledge receipt of the message.
type Handler func(Event) error

// msg is a abstract low level context which you can do manual reply ,ack or other operations asynchronously
type Msg interface {
	//convinent wrapper to fetch topic from Event
	Topic() string
	Event() *Event
	Ack() error
	Error() error
}

// Subscriber is a convenience return type for the Subscribe method
type Subscriber interface {
	Options() SubscribeOptions
	Topic()   string
	Unsubscribe() error
}
