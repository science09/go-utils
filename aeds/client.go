package aeds


/*
         A event-bus client is a long connection to a specified message-system server address with options as needed ,
   then users can publish message directly over this connection and create pull/push subscriber to handle personal events .
*/
type EventBusClient interface {
	Drain() error
	Close() error
	Publish(topic string,   m *Event) error
	Subscribe(topic string, h Handler,  opts ...SubscriberOptions) (Subscriber, error)
}

// Handler is used to process messages via a subscription of a topic.
// The handler is passed a publication interface which contains the
// message and optional Ack method to acknowledge receipt of the message.
type Handler func(Event) error

// Event is given to a subscription handler for processing
type Event interface {
	Topic() string
	Message() *Message
	Ack() error
	Error() error
}

// Subscriber is a convenience return type for the Subscribe method
type Subscriber interface {
	Options() SubscribeOptions
	Topic()   string
	Unsubscribe() error
}
