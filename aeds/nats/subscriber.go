package nats

import (
	"errors"
	. "github.com/apulisai/sdk/go-utils/aeds"
	"github.com/nats-io/nats.go"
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
}

func (s *subscriber) Topic() string {
	return s.options.Topic
}

func (s *subscriber) Options() SubscriberOptions {
	return *s.options
}

func (s *subscriber) Drain() {
	s.natsSub.Drain()
}

func (s *subscriber) Close() {
	s.natsSub.Unsubscribe()
}

func (s *subscriber) RTState() (*RetentionState, error) {
	return nil, errors.New("aeds: no state for non-persistent sub")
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
