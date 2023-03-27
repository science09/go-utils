package nats

import (
	"encoding/json"
	"errors"
	"fmt"
	. "github.com/apulisai/sdk/go-utils/aeds"
	"github.com/golang/protobuf/proto"
	"github.com/nats-io/nats.go"
	"github.com/rs/zerolog"
	"os"
	"strconv"
	"sync"
	"time"
)

const (
	_EMPTY_              = ""
	EventSource          = "src"
	EventId              = "Nats-Msg-Id" // Nats-Msg-Id : JetStream support idempotent message writes by ignoring duplicate messages as indicated by the Nats-Msg-Id header
	EventTime            = "time"
	EventSubject         = "subj"
	EventDataSchema      = "schema"
	EventDataContentType = "cType"
	EventName            = "EBN"
	EventClusterId       = "CID"
	EventOrg             = "ORG"
	EventNeedReply       = "resp"
	EventScope           = "scope"
)

var (
	ErrInvalidQueueName     = errors.New("aeds: invalid queue name")
	ErrInvalidQueuePolicy   = errors.New("aeds: invalid queue policy")
	ErrQueueExisted         = errors.New("aeds: queue has been existed")
	ErrInvalidConsumerName  = errors.New("aeds: invalid consumer name")
	ErrInvalidBindTopics    = errors.New("aeds: invalid bind topics")
	ErrInvalidCodec         = errors.New("aeds: invalid codec")
	ErrUnsupportedCodecType = errors.New("aeds: unsupported codec content type")
	ErrInvalidContent       = errors.New("aeds: invalid content data")
	ErrTimeOut              = errors.New("aeds: time out")
	ErrInvalidEventSource   = errors.New("aeds: invalid event source")
	ErrInvalidEventId       = errors.New("aeds: invalid event id")
	ErrInvalidEventHandler  = errors.New("aeds: invalid event handler")
	ErrQueueRequired        = errors.New("aeds: queue is required in pull subscriber")
	ErrNoState              = errors.New("aeds: no state for non-persistent sub")
	ErrClosedSubscriber     = errors.New("aeds: subscriber has been closed")
)

type message struct {
	natsMsg  *nats.Msg
	metadata *nats.MsgMetadata
	event    *Event
	codec    EventDataCodec
}

type logger struct {
	log      *zerolog.Logger
	logLevel LogLevel
}

type baseCodec struct {
	encode func(interface{}, *Event) error
	decode func(*Event) (interface{}, error)
}

type baseIdGenerator struct {
	index  int64
	mu     sync.Mutex
	nextId func(int64) string
}

func (msg *message) Topic() string {
	return msg.natsMsg.Subject
}

func (msg *message) Event() *Event {
	if msg.event == nil {
		msg.event = convertMsg2Event(msg)
	}
	return msg.event
}

func (msg *message) Ack() error {
	return msg.natsMsg.Ack()
}

func (msg *message) NAck() error {
	return msg.natsMsg.Nak()
}

func (msg *message) Reject() error {
	return msg.natsMsg.Term()
}

func (msg *message) InProgress() error {
	return msg.natsMsg.InProgress()
}

func (msg *message) Reply(event *Event) error {
	resp := convertEvent2Msg(event)
	if msg.natsMsg.Header == nil {
		return msg.natsMsg.RespondMsg(resp.natsMsg)
	}
	msgReply := msg.natsMsg.Header.Get(EventNeedReply)
	if msgReply == _EMPTY_ || msgReply == msg.natsMsg.Reply {
		return msg.natsMsg.RespondMsg(resp.natsMsg)
	}
	n := nats.Msg{
		Reply: msgReply,
		Sub:   msg.natsMsg.Sub,
	}
	return n.RespondMsg(resp.natsMsg)
}

func (msg *message) NeedReply() bool {
	return msg.natsMsg.Header != nil && msg.natsMsg.Header.Get(EventNeedReply) != _EMPTY_
}

func (msg *message) EventData() (interface{}, error) {
	if msg.event == nil {
		msg.event = convertMsg2Event(msg)
	}
	return msg.codec.Decode(msg.event)
}

func (msg *message) Timestamp() time.Time {
	if msg.event == nil {
		msg.event = convertMsg2Event(msg)
	}
	return msg.event.Time
}

func (msg *message) Id() string {
	if msg.event == nil {
		msg.event = convertMsg2Event(msg)
	}
	return msg.event.ID
}

func (msg *message) Sequence() uint64 {
	if msg.metadata == nil {
		metadata, err := msg.natsMsg.Metadata()
		if err != nil {
			return 0
		}
		msg.metadata = metadata
	}
	return msg.metadata.Sequence.Stream
}

func (codec *baseCodec) Encode(data interface{}, event *Event) error {
	return codec.encode(data, event)
}

func (codec *baseCodec) Decode(event *Event) (interface{}, error) {
	return codec.decode(event)
}

func (generator *baseIdGenerator) NextId() string {
	generator.mu.Lock()
	id := generator.nextId(generator.index)
	generator.index++
	generator.mu.Unlock()
	return id
}

func (l *logger) Level(logLevel LogLevel) Logger {
	if logLevel < None {
		logLevel = Info
	}
	l.logLevel = logLevel
	return l
}

func (l *logger) Fatal(msg string, a ...interface{}) {
	if l.logLevel < Fatal {
		return
	}
	l.log.Fatal().Msgf(msg, a...)
}

func (l *logger) Error(msg string, a ...interface{}) {
	if l.logLevel < Error {
		return
	}
	l.log.Error().Msgf(msg, a...)
}

func (l *logger) Warn(msg string, a ...interface{}) {
	if l.logLevel < Warn {
		return
	}
	l.log.Warn().Msgf(msg, a...)
}

func (l *logger) Info(msg string, a ...interface{}) {
	if l.logLevel < Info {
		return
	}
	l.log.Info().Msgf(msg, a...)
}

func (l *logger) Debug(msg string, a ...interface{}) {
	if l.logLevel < Debug {
		return
	}
	l.log.Debug().Msgf(msg, a...)
}

func (l *logger) Trace(msg string, a ...interface{}) {
	if l.logLevel < Trace {
		return
	}
	l.log.Trace().Msgf(msg, a...)
}

func getDefaultLogger(logLevel LogLevel) Logger {
	if logLevel < None {
		logLevel = Info
	}
	l := zerolog.New(os.Stdout)
	log := logger{
		log:      &l,
		logLevel: logLevel,
	}
	return &log
}

func GetDefaultCodec() EventDataCodec {
	return &baseCodec{
		encode: func(data interface{}, event *Event) error {
			switch event.DataContentType {
			case AEDS_EVENT_CONTENT_JSON, _EMPTY_:
				bytes, err := json.Marshal(data)
				if err != nil {
					return err
				}
				event.Data = bytes
				event.DataContentType = AEDS_EVENT_CONTENT_JSON
			case AEDS_EVENT_CONTENT_TEXT:
				str, ok := data.(string)
				if !ok {
					return ErrInvalidContent
				}
				event.Data = []byte(str)
			case AEDS_EVENT_CONTENT_BINARY:
				bytes, ok := data.([]byte)
				if !ok {
					return ErrInvalidContent
				}
				event.Data = bytes
			case AEDS_EVENT_CONTENT_PROTOBUF:
				p, ok := data.(proto.Message)
				if !ok {
					return ErrInvalidContent
				}
				bytes, err := proto.Marshal(p)
				if err != nil {
					return err
				}
				event.Data = bytes
			default:
				return ErrUnsupportedCodecType
			}
			return nil
		},
		decode: func(event *Event) (interface{}, error) {
			switch event.DataContentType {
			case AEDS_EVENT_CONTENT_JSON, _EMPTY_:
				var data interface{}
				err := json.Unmarshal(event.Data, &data)
				return data, err
			case AEDS_EVENT_CONTENT_TEXT:
				return string(event.Data), nil
			case AEDS_EVENT_CONTENT_BINARY:
				return event.Data, nil
			case AEDS_EVENT_CONTENT_PROTOBUF:
				var data proto.Message
				err := proto.Unmarshal(event.Data, data)
				if err != nil {
					return nil, err
				}
				return data, nil
			default:
				return nil, ErrUnsupportedCodecType
			}
		},
	}
}

func GetDefaultEventIdGenerator() EventIdGenerator {
	return &baseIdGenerator{
		index: 1,
		mu:    sync.Mutex{},
		nextId: func(index int64) string {
			return fmt.Sprintf("%d-%d", time.Now().UnixNano(), index)
		},
	}
}
func convertEvent2Msg(event *Event) *message {
	natsMsg := nats.NewMsg(event.Type)
	natsMsg.Data = event.Data
	natsMsg.Header = nats.Header{
		EventSource:          []string{event.Source},
		EventId:              []string{event.ID},
		EventTime:            []string{fmt.Sprintf("%d", event.Time.UnixNano())},
		EventSubject:         []string{event.Subject},
		EventDataSchema:      []string{event.DataSchema},
		EventDataContentType: []string{string(event.DataContentType)},
		EventName:            []string{event.AEDSEventBusName},
		EventClusterId:       []string{event.AEDSClusterId},
		EventOrg:             []string{event.AEDSOrganization},
		EventScope:           []string{event.AEDSEventMeta},
	}
	return &message{natsMsg: natsMsg}
}

func convertMsg2Event(msg *message) *Event {
	timeNano, err := strconv.ParseInt(msg.natsMsg.Header.Get(EventTime), 10, 64)
	if err != nil {
		timeNano = 0
	}
	sec := timeNano / (1e9)
	nsec := timeNano % (1e9)
	return &Event{
		Source:           msg.natsMsg.Header.Get(EventSource),
		ID:               msg.natsMsg.Header.Get(EventId),
		Type:             msg.Topic(),
		Subject:          msg.natsMsg.Header.Get(EventSubject),
		Time:             time.Unix(sec, nsec),
		DataSchema:       msg.natsMsg.Header.Get(EventDataSchema),
		DataContentType:  AEDS_EVENT_CONTENTTYPE(msg.natsMsg.Header.Get(EventDataContentType)),
		Data:             msg.natsMsg.Data,
		AEDSEventBusName: msg.natsMsg.Header.Get(EventName),
		AEDSClusterId:    msg.natsMsg.Header.Get(EventClusterId),
		AEDSOrganization: msg.natsMsg.Header.Get(EventOrg),
		AEDSEventMeta:    msg.natsMsg.Header.Get(EventScope),
	}
}
func convertHandler2NatsHandler(options *SubscriberOptions, log Logger) func(msg *nats.Msg) {
	return func(msg *nats.Msg) {
		var err error
		result, event := options.Handler(&message{
			natsMsg: msg,
			codec:   options.Codec,
		})
		defer func() {
			// do auto ack according to user callback return value
			if err != nil {
				log.Error("auto do msg reply err: %v", err)
			}
			switch result {
			case EVENT_HANDLE_SUCCESS:
				err = msg.Ack()
			case EVENT_HANDLE_NACK:
				err = msg.Nak()
			case EVENT_HANDLE_ASYNC: // do nothing , ack is due to caller
			case EVENT_HANDLE_INPROGRESS:
				err = msg.InProgress()
			case EVENT_HANDLE_REJECT:
				err = msg.Term()
			default:
				log.Fatal("unknown subscriber callback handle result !")
			}
		}()
		// do reply if necessary
		if event != nil && result == EVENT_HANDLE_SUCCESS {
			if msg.Reply != "" {
				resp := convertEvent2Msg(event)
				n := nats.Msg{
					Reply: msg.Reply,
					Sub:   msg.Sub,
				}
				err = n.RespondMsg(resp.natsMsg)
			} else {
				log.Warn("user callback provide data but request msg unexpect reply ,may wrong api call !")
			}
		}
	}
}

/*
func convertHandler2NatsHandler(options *SubscriberOptions, log Logger) func(msg *nats.Msg) {
	if options.AutoAck {
		return func(msg *nats.Msg) {
			var err error
			defer func() {
				if err != nil {
					log.Error("handle err: %v", err)
				}
			}()
			result, event := options.Handler(&message{
				natsMsg: msg,
				codec:   options.Codec,
			})
			if msg.Reply == _EMPTY_ {
				return
			}
			switch result {
			case EVENT_HANDLE_SUCCESS:
				defer func() {
					if err != nil {
						log.Error("in success ack, handle err: %v", err)
					}
					err = msg.Ack()
				}()
				if event == nil {
					return
				}
				resp := convertEvent2Msg(event)
				msgReply := msg.Header.Get(EventNeedReply)
				if msgReply == _EMPTY_ || msgReply == msg.Reply {
					err = msg.RespondMsg(resp.natsMsg)
					return
				}
				n := nats.Msg{
					Reply: msgReply,
					Sub:   msg.Sub,
				}
				err = n.RespondMsg(resp.natsMsg)
			case EVENT_HANDLE_NACK:
				err = msg.Nak()
			case EVENT_HANDLE_ASYNC:
				err = msg.Term()
			case EVENT_HANDLE_INPROGRESS:
				err = msg.InProgress()
			default:
				return
			}
		}
	}
	return func(msg *nats.Msg) {
		_, _ = options.Handler(&message{
			natsMsg: msg,
			codec:   options.Codec,
		})
	}

}*/

func getOrCreateStream(js nats.JetStreamContext, queue *RetentionPolicy) (*nats.StreamInfo, error) {
	switch queue.QueuePolicy {
	case AEDS_QUEUE_POLICY_UNCHECK:
		// return nil info
		return nil, nil
	case AEDS_QUEUE_POLICY_OPEN:
		return js.StreamInfo(queue.QueueName)
	case AEDS_QUEUE_POLICY_NEW:
		_, err := js.StreamInfo(queue.QueueName)
		if err == nil {
			return nil, ErrQueueExisted
		}
		if err != nats.ErrStreamNotFound {
			return nil, err
		}
		config := jetStreamConfigGenerator(queue)
		return js.AddStream(config)
	case AEDS_QUEUE_POLICY_CREATE:
		streamInfo, err := js.StreamInfo(queue.QueueName)
		if err == nil {
			return streamInfo, nil
		}
		if err != nats.ErrStreamNotFound {
			return nil, err
		}
		config := jetStreamConfigGenerator(queue)
		return js.AddStream(config)
	case AEDS_QUEUE_POLICY_REPLACE:
		streamInfo, err := js.StreamInfo(queue.QueueName)
		if err != nil && err != nats.ErrStreamNotFound {
			return nil, err
		}
		config := jetStreamConfigGenerator(queue)
		if err == nil {
			if compareStreamConfig(&streamInfo.Config, config) {
				return streamInfo, nil
			}
			return js.UpdateStream(config)
		}
		return js.AddStream(config)
	default:
		return nil, ErrInvalidQueuePolicy
	}
}

func compareStreamConfig(a, b *nats.StreamConfig) bool {
	subjectMap := make(map[string]bool)
	for _, sub := range a.Subjects {
		subjectMap[sub] = false
	}
	for _, sub := range a.Subjects {
		_, ok := subjectMap[sub]
		if !ok {
			return false
		}
		subjectMap[sub] = true
	}
	for _, existed := range subjectMap {
		if !existed {
			return false
		}
	}
	return a.Name == b.Name &&
		a.MaxAge == b.MaxAge &&
		a.MaxBytes == b.MaxBytes &&
		a.MaxMsgs == b.MaxMsgs &&
		a.MaxMsgSize == b.MaxMsgSize &&
		a.Retention == b.Retention &&
		a.Discard == b.Discard &&
		a.Duplicates == b.Duplicates &&
		a.Storage == b.Storage &&
		a.MaxConsumers == b.MaxConsumers
}

func getOrCreateConsumer(js nats.JetStreamContext, opts *SubscriberOptions, isPullMode bool) (*nats.ConsumerInfo, error) {
	if opts.ConsumerName == _EMPTY_ {
		return nil, nil
		//return nil, ErrInvalidConsumerName
	}

	if opts.Queue == nil || opts.Queue.QueueName == _EMPTY_ {
		return nil, ErrInvalidQueueName
	}

	consumerInfo, err := js.ConsumerInfo(opts.Queue.QueueName, opts.ConsumerName)
	if err == nil {
		if (consumerInfo.Config.DeliverSubject == _EMPTY_) == isPullMode {
			return consumerInfo, nil
		}
		if consumerInfo.Config.DeliverSubject == _EMPTY_ {
			return nil, nats.ErrPullSubscribeToPushConsumer
		}
		return nil, nats.ErrPullSubscribeRequired
	}

	if err != nats.ErrConsumerNotFound {
		return nil, err
	}

	config := consumerConfigGenerator(opts)
	if !isPullMode {
		config.DeliverSubject = nats.NewInbox()
		if opts.WorkGroup != _EMPTY_ {
			config.DeliverGroup = opts.WorkGroup
		}
	}
	consumerInfo, err = js.AddConsumer(opts.Queue.QueueName, config)
	return consumerInfo, err
}

func jetStreamConfigGenerator(queue *RetentionPolicy) *nats.StreamConfig {
	cfg := nats.StreamConfig{}
	cfg.Name = queue.QueueName
	cfg.Subjects = queue.BindTopics
	cfg.MaxAge = queue.MaxAge
	cfg.MaxBytes = int64(queue.MaxBytes)
	cfg.MaxMsgs = int64(queue.MaxMsgs)
	cfg.MaxMsgSize = int32(queue.MaxMsgSize)
	cfg.Retention = aedsRetention2NatsRetention(queue.Retention)
	cfg.Discard = aedsDiscard2NatsDiscard(queue.Discard)
	cfg.Duplicates = queue.DeDuplicate
	cfg.Storage = aedsPersist2NatsStorage(queue.Persist)
	cfg.MaxConsumers = queue.MaxConsumers
	return &cfg
}

func subOptsGenerator(opts *SubscriberOptions, isPullMode bool) []nats.SubOpt {
	natsOpts := make([]nats.SubOpt, 0)
	if !isPullMode && opts.ConsumerName != "" {
		natsOpts = append(natsOpts, nats.Durable(opts.ConsumerName))
	}
	natsOpts = append(natsOpts, nats.ManualAck())
	natsOpts = append(natsOpts, nats.BindStream(opts.Queue.QueueName))

	switch opts.DeliverPolicy {
	case AEDS_CONSUMER_START_ALL:
		natsOpts = append(natsOpts, nats.DeliverAll())
	case AEDS_CONSUMER_START_SEQUENCE:
		natsOpts = append(natsOpts, nats.StartSequence(opts.StartSequence))
	case AEDS_CONSUMER_START_AFTER_TIME:
		natsOpts = append(natsOpts, nats.StartTime(opts.StartAfter))
	case AEDS_CONSUMER_LAST:
		natsOpts = append(natsOpts, nats.DeliverLast())
	default:
		natsOpts = append(natsOpts, nats.DeliverAll())
	}
	return natsOpts
}

func consumerConfigGenerator(opts *SubscriberOptions) *nats.ConsumerConfig {
	cfg := nats.ConsumerConfig{}
	cfg.Durable = opts.ConsumerName
	cfg.FilterSubject = opts.Topic
	switch opts.DeliverPolicy {
	case AEDS_CONSUMER_START_ALL:
		cfg.DeliverPolicy = nats.DeliverAllPolicy
	case AEDS_CONSUMER_START_SEQUENCE:
		cfg.DeliverPolicy = nats.DeliverByStartSequencePolicy
		cfg.OptStartSeq = opts.StartSequence
	case AEDS_CONSUMER_START_AFTER_TIME:
		cfg.DeliverPolicy = nats.DeliverByStartTimePolicy
		cfg.OptStartTime = &opts.StartAfter
	case AEDS_CONSUMER_LAST:
		cfg.DeliverPolicy = nats.DeliverLastPolicy
	default:
		cfg.DeliverPolicy = nats.DeliverAllPolicy
	}
	if opts.AutoAck {
		//@TODO: only push mode subscriber allow ack none meaning auto ack ???
		//cfg.AckPolicy = nats.AckAllPolicy
		cfg.AckPolicy = nats.AckNonePolicy
	} else {
		cfg.AckPolicy = nats.AckExplicitPolicy
	}
	return &cfg
}

func aedsDeliver2NatsDeliver(policy AEDS_CONSUMER_DELIVER_POLICY) nats.DeliverPolicy {
	switch policy {
	case AEDS_CONSUMER_START_ALL:
		return nats.DeliverAllPolicy
	case AEDS_CONSUMER_START_SEQUENCE:
		return nats.DeliverByStartSequencePolicy
	case AEDS_CONSUMER_START_AFTER_TIME:
		return nats.DeliverByStartTimePolicy
	default:
		return nats.DeliverAllPolicy
	}
}

func aedsRetention2NatsRetention(policy AEDS_RETENTION_POLICY) nats.RetentionPolicy {
	switch policy {
	case AEDS_RETENTION_LIMITS:
		return nats.LimitsPolicy
	case AEDS_RETENTION_INTEREST:
		return nats.InterestPolicy
	case AEDS_RETENTION_WORK_QUEUE:
		return nats.WorkQueuePolicy
	default:
		return nats.LimitsPolicy
	}
}

func aedsDiscard2NatsDiscard(policy AEDS_RETENTION_DISCARD_POLICY) nats.DiscardPolicy {
	switch policy {
	case AEDS_RETENTION_DISCARD_OLD:
		return nats.DiscardOld
	case AEDS_RETENTION_DISCARD_NEW:
		return nats.DiscardNew
	default:
		return nats.DiscardOld
	}
}

func aedsPersist2NatsStorage(persist AEDS_RETENTION_PERSIST_POLICY) nats.StorageType {
	switch persist {
	case AEDS_RETENTION_MEM_ONLY:
		return nats.MemoryStorage
	case AEDS_RETENTION_PERSIST_FILE:
		return nats.FileStorage
	default:
		return nats.FileStorage
	}
}
