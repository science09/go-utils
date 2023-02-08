package nats

import (
	. "github.com/apulisai/sdk/go-utils/aeds"
	"github.com/nats-io/nats.go"
	"time"
)

type publisher struct {
	conn    *nats.Conn
	options PublisherOptions
	log     Logger
}

type jetStreamPublisher struct {
	publisher
	js nats.JetStreamContext
}

type pubAck struct {
	ack   *nats.PubAck
	event *Event
	err   error
}

func (p *publisher) Options() PublisherOptions {
	return p.options
}

func (p *publisher) Publish(topic string, event *Event) PubAck {
	err := preHandle(topic, event, p.options)
	if err != nil {
		return &pubAck{
			event: event,
			err:   err,
		}
	}
	msg := convertEvent2Msg(event)
	err = p.conn.PublishMsg(msg.natsMsg)
	return &pubAck{
		event: event,
		err:   err,
	}
}

func (p *publisher) PublishAsync(topic string, event *Event, callback PubCallback) {
	ack := p.Publish(topic, event)
	callback(ack)
}

func (p *publisher) Request(topic string, event *Event, timeout time.Duration) (*Event, error) {
	err := preHandle(topic, event, p.options)
	if err != nil {
		return nil, err
	}
	if timeout == 0 {
		timeout = p.options.AckWait
	}
	msg := convertEvent2Msg(event)
	msg.natsMsg.Reply = nats.NewInbox()
	msg.natsMsg.Header.Set(EventNeedReply, msg.natsMsg.Reply)
	natsMsgChan := make(chan *nats.Msg, 3)
	defer close(natsMsgChan)
	sub, err := p.conn.ChanSubscribe(msg.natsMsg.Reply, natsMsgChan)
	if err != nil {
		return nil, err
	}
	defer sub.Unsubscribe()
	err = p.conn.PublishMsg(msg.natsMsg)
	if err != nil {
		return nil, err
	}
	for {
		select {
		case natsMsg := <-natsMsgChan:
			if natsMsg.Header == nil {
				continue
			}
			return convertMsg2Event(&message{natsMsg: natsMsg}), nil
		case <-time.After(timeout):
			return nil, ErrTimeOut
		}
	}
}

func (p *publisher) RequestAsync(topic string, event *Event, timeout time.Duration, callback RequestCallback) {
	go func() {
		reply, err := p.Request(topic, event, timeout)
		callback(event, reply, err)
	}()
}

func (p *publisher) Close() {
	return
}

func (p *publisher) UserPub(topic string, data interface{}, opts ...UserPubOpt) PubAck {
	if p.options.Codec == nil || p.options.Codec.Encode == nil {
		return &pubAck{
			err: ErrInvalidCodec,
		}
	}
	var event = &Event{}
	err := p.options.Codec.Encode(data, event)
	if err != nil {
		return &pubAck{
			event: event,
			err:   err,
		}
	}
	for _, opt := range opts {
		if opt != nil {
			opt(event)
		}
	}
	return p.Publish(topic, event)
}

func (p *publisher) UserPubAsync(topic string, data interface{}, callback UserPubCallback, opts ...UserPubOpt) {
	if p.options.Codec == nil || p.options.Codec.Encode == nil || p.options.Codec.Decode == nil {
		callback(topic, data, &pubAck{
			err: ErrInvalidCodec,
		})
		return
	}
	var event = &Event{}
	err := p.options.Codec.Encode(data, event)
	if err != nil {
		callback(topic, data, &pubAck{
			event: event,
			err:   err,
		})
		return
	}
	for _, opt := range opts {
		if opt != nil {
			opt(event)
		}
	}
	p.PublishAsync(topic, event, func(ack PubAck) {
		callback(topic, data, ack)
	})
}

func (p *jetStreamPublisher) Options() PublisherOptions {
	return p.options
}

func (p *jetStreamPublisher) Publish(topic string, event *Event) PubAck {
	err := preHandle(topic, event, p.options)
	if err != nil {
		return &pubAck{
			event: event,
			err:   err,
		}
	}
	msg := convertEvent2Msg(event)
	natsAck, err := p.js.PublishMsg(msg.natsMsg, nats.MsgId(event.ID))
	return &pubAck{
		ack:   natsAck,
		event: event,
		err:   err,
	}
}

func (p *jetStreamPublisher) PublishAsync(topic string, event *Event, callback PubCallback) {
	err := preHandle(topic, event, p.options)
	if err != nil {
		callback(&pubAck{
			event: event,
			err:   err,
		})
		return
	}
	msg := convertEvent2Msg(event)
	paf, err := p.js.PublishMsgAsync(msg.natsMsg, nats.AckWait(p.options.AckWait))
	if err != nil {
		callback(&pubAck{
			event: event,
			err:   err,
		})
		return
	}
	go func() {
		ack := asyncHandler(paf, event)
		callback(ack)
	}()
}

func (p *jetStreamPublisher) Request(topic string, event *Event, timeout time.Duration) (*Event, error) {
	err := preHandle(topic, event, p.options)
	if err != nil {
		return nil, err
	}
	if timeout == 0 {
		timeout = p.options.AckWait
	}
	msg := convertEvent2Msg(event)
	msg.natsMsg.Reply = nats.NewInbox()
	msg.natsMsg.Header.Set(EventNeedReply, msg.natsMsg.Reply)
	natsMsgChan := make(chan *nats.Msg, 3)
	defer close(natsMsgChan)
	sub, err := p.conn.ChanSubscribe(msg.natsMsg.Reply, natsMsgChan)
	if err != nil {
		return nil, err
	}
	defer sub.Unsubscribe()
	err = p.conn.PublishMsg(msg.natsMsg)
	if err != nil {
		return nil, err
	}
	for {
		select {
		case natsMsg := <-natsMsgChan:
			if natsMsg.Header == nil {
				continue
			}
			return convertMsg2Event(&message{natsMsg: natsMsg}), nil
		case <-time.After(timeout):
			return nil, ErrTimeOut
		}
	}
}

func (p *jetStreamPublisher) RequestAsync(topic string, event *Event, timeout time.Duration, callback RequestCallback) {
	go func() {
		reply, err := p.Request(topic, event, timeout)
		callback(event, reply, err)
	}()
}

func (p *jetStreamPublisher) Close() {
	return
}

func (p *jetStreamPublisher) UserPub(topic string, data interface{}, opts ...UserPubOpt) PubAck {
	if p.options.Codec == nil || p.options.Codec.Encode == nil {
		return &pubAck{
			err: ErrInvalidCodec,
		}
	}
	var event = &Event{}
	err := p.options.Codec.Encode(data, event)
	if err != nil {
		return &pubAck{
			event: event,
			err:   err,
		}
	}
	for _, opt := range opts {
		if opt != nil {
			opt(event)
		}
	}
	return p.Publish(topic, event)
}

func (p *jetStreamPublisher) UserPubAsync(topic string, data interface{}, callback UserPubCallback, opts ...UserPubOpt) {
	if p.options.Codec == nil || p.options.Codec.Encode == nil || p.options.Codec.Decode == nil {
		callback(topic, data, &pubAck{
			err: ErrInvalidCodec,
		})
		return
	}
	var event = &Event{}
	err := p.options.Codec.Encode(data, event)
	if err != nil {
		callback(topic, data, &pubAck{
			event: event,
			err:   ErrInvalidCodec,
		})
		return
	}
	for _, opt := range opts {
		if opt != nil {
			opt(event)
		}
	}

	p.PublishAsync(topic, event, func(ack PubAck) {
		callback(topic, data, ack)
	})
	return
}

func preHandle(topic string, event *Event, opts PublisherOptions) error {
	event.Type = topic
	if event.Source == _EMPTY_ {
		if opts.Source == _EMPTY_ {
			return ErrInvalidEventSource
		}
		event.Source = opts.Source
	}
	if event.ID == _EMPTY_ {
		if opts.NextId == nil {
			return ErrInvalidEventId
		}
		event.ID = opts.NextId.NextId()
	}
	if event.Time.IsZero() {
		event.Time = time.Now()
	}
	return nil
}

func asyncHandler(paf nats.PubAckFuture, event *Event) PubAck {
	select {
	case ack := <-paf.Ok():
		return &pubAck{
			event: event,
			ack:   ack,
		}
	case err := <-paf.Err():
		return &pubAck{
			event: event,
			err:   err,
		}
	}
}

func (ack *pubAck) Sequence() uint64 {
	if ack.ack == nil {
		return 0
	}
	return ack.ack.Sequence
}
func (ack *pubAck) Duplicate() bool {
	if ack.ack == nil {
		return false
	}
	return ack.ack.Duplicate
}
func (ack *pubAck) Event() *Event {
	return ack.event
}
func (ack *pubAck) Error() error {
	//return ack.err
	return translateWithAedsPubError(ack.err)
}
