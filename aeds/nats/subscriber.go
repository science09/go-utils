package nats

import (
	"fmt"
	. "github.com/apulisai/sdk/go-utils/aeds"
	"github.com/nats-io/nats.go"
	"time"
)

type jetStreamSubscriber struct {
	subscriber
	js nats.JetStreamContext
}

type subscriber struct {
	natsSub *nats.Subscription
	options *SubscriberOptions
}

type pullSubscriber struct {
	subscriber
	js nats.JetStreamContext
}

func (s *subscriber) Topic() string {
	return s.options.Topic
}

func (s *subscriber) Options() SubscriberOptions {
	return *s.options
}

func (s *subscriber) Drain() {
	err := s.natsSub.Drain()
	if err != nil {
		fmt.Println(err)
	}
}

func (s *subscriber) Close() {
	err := s.natsSub.Unsubscribe()
	if err != nil {
		fmt.Println(err)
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
		msgs = append(msgs, &message{
			natsMsg: natsMsg,
			codec:   s.options.Codec,
		})
	}
	return msgs, nil
}

func (s *pullSubscriber) EventChannel() <-chan Msg {
	// todo: not supported here
	msgCh := make(chan Msg, 0)
	go func() {
		for s.natsSub.IsValid() {
			natsMsgs, err := s.natsSub.Fetch(1, nats.MaxWait(time.Second))
			if err != nil {
				fmt.Println(err)
				continue
			}
			msgCh <- &message{
				natsMsg: natsMsgs[0],
				codec:   s.options.Codec,
			}
		}
	}()
	return msgCh
}
