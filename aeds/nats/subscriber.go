package nats

import (
	. "github.com/apulisai/sdk/go-utils/aeds"
	"github.com/nats-io/nats.go"
	"sync"
	"time"
)

type subscriber struct {
	natsSub *nats.Subscription
	options *SubscriberOptions
	log     Logger
}

type jetStreamSubscriber struct {
	subscriber
	js nats.JetStreamContext
}

type pullSubscriber struct {
	subscriber
	js nats.JetStreamContext
}

type chanSubscriber struct {
	subscriber
	msgChan     chan Msg
	natsMsgChan chan *nats.Msg
	mu          sync.Mutex
	closed      bool
	js          nats.JetStreamContext
}

func (s *subscriber) Topic() string {
	return s.options.Topic
}

func (s *subscriber) Options() SubscriberOptions {
	return *s.options
}

func (s *subscriber) Drain() {
	s.log.Debug("subscriber drain called")
	err := s.natsSub.Drain()
	if err != nil {
		s.log.Error("drain err: %v", err)
	}
}

func (s *subscriber) Close() {
	s.log.Debug("subscriber close called")
	err := s.natsSub.Unsubscribe()
	if err != nil {
		s.log.Error("close err: %v", err)
	}
}

func (s *subscriber) RTState() (*RetentionState, error) {
	return nil, ErrNoState
}

func (s *jetStreamSubscriber) RTState() (*RetentionState, error) {
	streamInfo, err := s.js.StreamInfo(s.options.Queue.QueueName)
	if err != nil {
		return nil, err
	}
	state := streamInfo.State
	return &RetentionState{
		Msgs:      state.Msgs,
		Bytes:     state.Bytes,
		FirstSeq:  state.FirstSeq,
		FirstTime: state.FirstTime,
		LastSeq:   state.LastSeq,
		LastTime:  state.LastTime,
		Consumers: state.Consumers,
	}, nil
}

func (s *pullSubscriber) RTState() (*RetentionState, error) {
	streamInfo, err := s.js.StreamInfo(s.options.Queue.QueueName)
	if err != nil {
		return nil, err
	}
	state := streamInfo.State
	return &RetentionState{
		Msgs:      state.Msgs,
		Bytes:     state.Bytes,
		FirstSeq:  state.FirstSeq,
		FirstTime: state.FirstTime,
		LastSeq:   state.LastSeq,
		LastTime:  state.LastTime,
		Consumers: state.Consumers,
	}, nil
}

func (s *pullSubscriber) FetchEvent(batch int, timeout time.Duration) ([]Msg, error) {
	natsMsgs, err := s.natsSub.Fetch(batch, nats.MaxWait(timeout))
	if err != nil {
		return nil, err
	}
	msgs := make([]Msg, 0)
	for _, natsMsg := range natsMsgs {
		if s.options.AutoAck {
			err := natsMsg.Ack()
			s.log.Error("aeds: auto ack err: %v", err)
		}
		msgs = append(msgs, &message{
			natsMsg: natsMsg,
			codec:   s.options.Codec,
		})
	}
	return msgs, nil
}

func (s *chanSubscriber) RTState() (*RetentionState, error) {
	if s.js == nil {
		return nil, ErrNoState
	}
	streamInfo, err := s.js.StreamInfo(s.options.Queue.QueueName)
	if err != nil {
		return nil, err
	}
	state := streamInfo.State
	return &RetentionState{
		Msgs:      state.Msgs,
		Bytes:     state.Bytes,
		FirstSeq:  state.FirstSeq,
		FirstTime: state.FirstTime,
		LastSeq:   state.LastSeq,
		LastTime:  state.LastTime,
		Consumers: state.Consumers,
	}, nil
}

func (s *chanSubscriber) NextMsg(timeout time.Duration) (Msg, error) {
	if s.closed {
		return nil, ErrClosedSubscriber
	}
	select {
	case msg := <-s.msgChan:
		return msg, nil
	case <-time.After(timeout):
		return nil, ErrTimeOut
	}
}

func (s *chanSubscriber) EventChannel() <-chan Msg {
	return s.msgChan
}

//@TODO: need close allocated channel ???
func (s *chanSubscriber) Drain() {
	s.subscriber.Drain()
	s.CloseChannel()
}

func (s *chanSubscriber) Close() {
	s.subscriber.Close()
	s.CloseChannel()
}

func (s *chanSubscriber) CloseChannel() {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.closed = true
	close(s.natsMsgChan)
	//close(s.msgChan)
	s.mu.Unlock()
}
