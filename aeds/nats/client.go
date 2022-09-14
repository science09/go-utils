package nats

import (
	"errors"
	. "github.com/apulisai/sdk/go-utils/aeds"
	"github.com/nats-io/nats.go"
)

type eventBusClient struct {
	conn *nats.Conn
}

func (client *eventBusClient) Drain() error {
	return client.conn.Drain()
}

func (client *eventBusClient) Close() error {
	client.conn.Close()
	return nil
}

func (client *eventBusClient) CreatePublisher(options *PublisherOptions) (Publisher, error) {
	basePublisher := publisher{
		conn:    client.conn,
		options: *options,
	}
	if options.Queue == nil {
		return &basePublisher, nil
	}
	js, err := basePublisher.conn.JetStream(nats.MaxWait(options.AckWait))
	if err != nil {
		return nil, err
	}
	config, err := jetStreamConfigGenerator(options.Queue)
	if err != nil {
		return nil, err
	}
	streamInfo, err := js.AddStream(config)
	if err != nil {
		return nil, err
	}
	return &jetStreamPublisher{
		js:         js,
		streamInfo: streamInfo,
		publisher:  basePublisher,
	}, nil
}

func (client *eventBusClient) CreateSubscriber(handler EventHandler, options *SubscriberOptions) (Subscriber, error) {
	natsHandler := func(msg *nats.Msg) {
		handler(&message{natsMsg: msg})
	}

	jsSub := jetStreamSubscriber{
		subscriber: subscriber{
			options: options,
		},
	}

	js, err := client.conn.JetStream()
	if err != nil {
		return nil, err
	}
	jsSub.js = js
	stream := _EMPTY_

	if options.Queue != nil {
		_, err = js.StreamInfo(options.Queue.QueueName)
		if err != nil {
			if err != nats.ErrStreamNotFound {
				return nil, err
			}

			config, err := jetStreamConfigGenerator(options.Queue)
			if err != nil {
				return nil, err
			}
			_, err = js.AddStream(config)
			if err != nil {
				return nil, err
			}
		}
		stream = options.Queue.QueueName
	}

	if options.ConsumerName != _EMPTY_ && stream != _EMPTY_ {
		_, err = js.ConsumerInfo(stream, options.ConsumerName)
		if err != nil {
			if err != nats.ErrConsumerNotFound {
				return nil, err
			}

			config, err := consumerConfigGenerator(options)
			if err != nil {
				return nil, err
			}
			_, err = js.AddConsumer(stream, config)
			if err != nil {
				return nil, err
			}
		}
	}

	natsOpts := subOptsGenerator(options)

	if options.WorkGroup == _EMPTY_ {
		jsSub.natsSub, err = js.Subscribe(options.Topic, natsHandler, natsOpts...)
		if err == nil {
			return &jsSub, nil
		}
		if err != nats.ErrNoMatchingStream {
			return nil, err
		}

		jsSub.natsSub, err = client.conn.Subscribe(options.Topic, natsHandler)
		if err != nil {
			return nil, err
		}
		return &jsSub.subscriber, nil
	}

	jsSub.natsSub, err = js.QueueSubscribe(options.Topic, options.WorkGroup, natsHandler, natsOpts...)
	if err == nil {
		return &jsSub, nil
	}
	if err != nats.ErrNoMatchingStream {
		return nil, err
	}

	jsSub.natsSub, err = client.conn.QueueSubscribe(options.Topic, options.WorkGroup, natsHandler)
	if err != nil {
		return nil, err
	}
	return &jsSub.subscriber, nil
}

func (client *eventBusClient) CreatePullSubscriber(options *SubscriberOptions) (PullSubscriber, error) {
	return nil, nil
}

func (client *eventBusClient) DriverName() string {
	return AEDS_DRIVER_NATS
}

func (client *eventBusClient) RemoveQueue(queue string) error {
	js, err := client.conn.JetStream()
	if err != nil {
		return err
	}
	err = js.DeleteStream(queue)
	return err
}

func jetStreamConfigGenerator(queue *RetentionPolicy) (*nats.StreamConfig, error) {
	cfg := nats.StreamConfig{}
	if queue.QueueName == _EMPTY_ {
		return nil, errors.New("aeds: invalid queue name")
	}
	if len(queue.BindTopics) == 0 {
		return nil, errors.New("aeds: invalid bind topics")
	}
	cfg.Name = queue.QueueName
	cfg.MaxAge = queue.MaxAge
	cfg.MaxBytes = int64(queue.MaxBytes)
	cfg.MaxMsgs = int64(queue.MaxMsgs)
	cfg.MaxMsgSize = int32(queue.MaxMsgSize)
	cfg.Retention = aedsRetention2NatsRetention(queue.Retention)
	cfg.Discard = aedsDiscard2NatsDiscard(queue.Discard)
	cfg.Duplicates = queue.DeDuplicate
	cfg.Storage = aedsPersist2NatsStorage(queue.Persist)
	cfg.MaxConsumers = queue.MaxConsumers
	return &cfg, nil
}

func subOptsGenerator(opts *SubscriberOptions) []nats.SubOpt {
	natsOpts := make([]nats.SubOpt, 0)
	if !opts.AutoAck {
		natsOpts = append(natsOpts, nats.ManualAck())
	}

	switch opts.DeliverPolicy {
	case AEDS_CONSUMER_START_ALL:
		natsOpts = append(natsOpts, nats.DeliverAll())
	case AEDS_CONSUMER_START_SEQUENCE:
		natsOpts = append(natsOpts, nats.StartSequence(opts.StartSequence))
	case AEDS_CONSUMER_START_AFTER_TIME:
		natsOpts = append(natsOpts, nats.StartTime(opts.StartAfter))
	default:
		natsOpts = append(natsOpts, nats.DeliverAll())
	}

	stream := _EMPTY_
	if opts.Queue != nil {
		stream = opts.Queue.QueueName
	}

	if stream != _EMPTY_ && opts.ConsumerName != _EMPTY_ {
		natsOpts = append(natsOpts, nats.Bind(stream, opts.ConsumerName))
	} else if opts.ConsumerName != _EMPTY_ {
		natsOpts = append(natsOpts, nats.Durable(opts.ConsumerName))
	} else if stream != _EMPTY_ {
		natsOpts = append(natsOpts, nats.BindStream(stream))
	}

	return natsOpts
}

func consumerConfigGenerator(opts *SubscriberOptions) (*nats.ConsumerConfig, error) {
	cfg := nats.ConsumerConfig{}
	return &cfg, nil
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

func Open(options *Options) (EventBusClient, error) {
	natsOpts := make([]nats.Option, 0)
	natsOpts = append(natsOpts, nats.Timeout(options.Timeout))
	if options.Handler != nil {
		if options.Handler.OnReconnect != nil {
			natsOpts = append(natsOpts, nats.ReconnectHandler(func(conn *nats.Conn) {
				options.Handler.OnReconnect(&eventBusClient{
					conn: conn,
				})
			}))
		}
		if options.Handler.OnDisconnect != nil {
			natsOpts = append(natsOpts, nats.DisconnectErrHandler(func(conn *nats.Conn, err error) {
				options.Handler.OnDisconnect(&eventBusClient{
					conn: conn,
				})
			}))
		}
		if options.Handler.OnClose != nil {
			natsOpts = append(natsOpts, nats.ClosedHandler(func(conn *nats.Conn) {
				options.Handler.OnClose(&eventBusClient{
					conn: conn,
				})
			}))
		}
	}
	switch options.EventBusDialer.Auth {
	case AEDS_AUTH_NONE:
		// do nothing here
	case AEDS_AUTH_USER_PWD:
		natsOpts = append(natsOpts, nats.UserInfo(options.EventBusDialer.User, options.EventBusDialer.Secret))
	case AEDS_AUTH_TOKEN:
		// todo
		natsOpts = append(natsOpts, nats.Token(_EMPTY_))
	case AEDS_AUTH_JWT_TOKEN:
		// todo
		natsOpts = append(natsOpts, nats.UserJWT(nil, nil))
	case AEDS_AUTH_TLS_CERTIFICATE:
		// todo
		natsOpts = append(natsOpts, nats.Secure(nil))
	default:
		return nil, ErrConnInvalidDialer
	}

	connect, err := nats.Connect(options.Connect, natsOpts...)
	if err != nil {
		return nil, err
	}
	return &eventBusClient{
		conn: connect,
	}, nil
}
