package nats

import (
	"encoding/json"
	. "github.com/apulisai/sdk/go-utils/aeds"
	"github.com/nats-io/nats.go"
	"sync"
)

type eventBusClient struct {
	conn    *nats.Conn
	options *Options
	js      nats.JetStreamContext
	jsErr   error
	log     Logger
}

func (client *eventBusClient) getJs(opts ...nats.JSOpt) (nats.JetStreamContext, error) {
	if client.jsErr != nil {
		client.js, client.jsErr = client.conn.JetStream(opts...)
	}
	return client.js, client.jsErr
}

func (client *eventBusClient) Drain() error {
	return client.conn.Drain()
}

func (client *eventBusClient) Close() error {
	client.conn.Close()
	return nil
}

func (client *eventBusClient) CreatePublisher(options *PublisherOptions) (Publisher, error) {
	if options.Codec == nil {
		options.Codec = GetDefaultCodec()
	}

	if options.NextId == nil {
		options.NextId = GetDefaultEventIdGenerator()
	}

	basePublisher := publisher{
		conn:    client.conn,
		options: *options,
		log:     client.log,
	}

	if options.Queue == nil {
		return &basePublisher, nil
	}

	js, err := client.getJs(options.JsOpts...)
	if err != nil {
		return nil, err
	}

	_, err = getOrCreateStream(js, options.Queue)
	if err != nil {
		return nil, err
	}

	return &jetStreamPublisher{
		js:        js,
		publisher: basePublisher,
	}, nil
}

func (client *eventBusClient) CreateSubscriber(handler EventHandler, options *SubscriberOptions) (Subscriber, error) {
	var err error
	if handler == nil {
		if options.Handler == nil {
			return nil, ErrInvalidEventHandler
		}
	} else {
		options.Handler = handler
	}

	if options.Codec == nil {
		options.Codec = GetDefaultCodec()
	}

	natsHandler := convertHandler2NatsHandler(options, client.log)

	baseSub := subscriber{
		options: options,
		log:     client.log,
	}

	if options.Queue == nil {
		if options.WorkGroup == _EMPTY_ {
			baseSub.natsSub, err = client.conn.Subscribe(options.Topic, natsHandler)
			return &baseSub, err
		}
		baseSub.natsSub, err = client.conn.QueueSubscribe(options.Topic, options.WorkGroup, natsHandler)
		return &baseSub, err
	}

	if options.Queue.QueueName == _EMPTY_ && options.Queue.QueuePolicy != AEDS_QUEUE_POLICY_UNCHECK {
		return nil, ErrInvalidQueueName
	}

	js, err := client.getJs(options.JsOpts...)
	if err != nil {
		return nil, err
	}

	jsSub := jetStreamSubscriber{
		subscriber: subscriber{
			options: options,
			log:     client.log,
		},
		js: js,
	}

	_, err = getOrCreateStream(js, options.Queue)
	if err != nil {
		return nil, err
	}

	_, err = getOrCreateConsumer(js, options, false)
	if err != nil {
		return nil, err
	}

	natsOpts := subOptsGenerator(options, false)

	if options.WorkGroup == _EMPTY_ {
		jsSub.natsSub, err = js.Subscribe(options.Topic, natsHandler, natsOpts...)
		return &jsSub, err
	}
	jsSub.natsSub, err = js.QueueSubscribe(options.Topic, options.WorkGroup, natsHandler, natsOpts...)
	return &jsSub.subscriber, err
}

func (client *eventBusClient) CreatePullSubscriber(options *SubscriberOptions) (PullSubscriber, error) {
	if options.Queue == nil {
		return nil, ErrQueueRequired
	}

	if options.Codec == nil {
		options.Codec = GetDefaultCodec()
	}

	pullSub := pullSubscriber{
		subscriber: subscriber{
			options: options,
			log:     client.log,
		},
	}

	js, err := client.getJs(options.JsOpts...)
	if err != nil {
		return nil, err
	}
	pullSub.js = js

	_, err = getOrCreateStream(js, options.Queue)
	if err != nil {
		return nil, err
	}

	_, err = getOrCreateConsumer(js, options, true)
	if err != nil {
		return nil, err
	}

	natsOpts := subOptsGenerator(options, true)
	// Attention: workGroup not supported here
	pullSub.natsSub, err = js.PullSubscribe(options.Topic, options.ConsumerName, natsOpts...)
	return &pullSub, err
}

func (client *eventBusClient) CreatePullChanSubscriber(options *SubscriberOptions) (PullChanSubscriber, error) {
	var err error
	var pullChanSub pullChanSubscriber
	defer func() {
		if err != nil {
			return
		}
		pullChanSub.msgChan = make(chan Msg)
		pullChanHandler := func() {
			for !pullChanSub.closed {
				msgs, err := pullChanSub.natsSub.Fetch(1, nats.MaxWait(client.options.Timeout))
				if err != nil {
					client.log.Debug("aeds: pull chan fetch event err: %v", err)
					continue
				}
				pullChanSub.msgChan <- &message{
					natsMsg: msgs[0],
					codec:   options.Codec,
				}
			}
			close(pullChanSub.msgChan)
		}
		if options.Queue != nil && options.AutoAck {
			pullChanHandler = func() {
				for !pullChanSub.closed {
					msgs, err := pullChanSub.natsSub.Fetch(1, nats.MaxWait(client.options.Timeout))
					if err != nil {
						client.log.Debug("aeds: pull chan fetch event err: %v", err)
						continue
					}
					err = msgs[0].Ack()
					if err != nil {
						client.log.Error("aeds: auto ack err: %v", err)
					}
					pullChanSub.msgChan <- &message{
						natsMsg: msgs[0],
						codec:   options.Codec,
					}
				}
				close(pullChanSub.msgChan)
			}
		}
		go pullChanHandler()
	}()

	if options.Queue == nil {
		return nil, ErrQueueRequired
	}

	if options.Codec == nil {
		options.Codec = GetDefaultCodec()
	}

	pullChanSub = pullChanSubscriber{
		subscriber: subscriber{
			options: options,
			log:     client.log,
		},
		mu: sync.Mutex{},
	}

	js, err := client.getJs(options.JsOpts...)
	if err != nil {
		return nil, err
	}
	pullChanSub.js = js

	_, err = getOrCreateStream(js, options.Queue)
	if err != nil {
		return nil, err
	}

	_, err = getOrCreateConsumer(js, options, true)
	if err != nil {
		return nil, err
	}

	natsOpts := subOptsGenerator(options, true)
	// Attention: workGroup not supported here
	pullChanSub.natsSub, err = js.PullSubscribe(options.Topic, options.ConsumerName, natsOpts...)
	return &pullChanSub, err
}

func (client *eventBusClient) CreateChanSubscriber(pendingMsgs int, options *SubscriberOptions) (ChanSubscriber, error) {
	var err error
	var chSub chanSubscriber
	defer func() {
		if err != nil {
			return
		}
		chSub.msgChan = make(chan Msg, pendingMsgs)
		chanHandler := func() {
			for natsMsg := range chSub.natsMsgChan {
				chSub.msgChan <- &message{
					natsMsg: natsMsg,
					codec:   options.Codec,
				}
			}
			close(chSub.msgChan)
		}
		if options.Queue != nil && options.AutoAck {
			chanHandler = func() {
				for natsMsg := range chSub.natsMsgChan {
					err := natsMsg.Ack()
					if err != nil {
						client.log.Error("aeds: auto ack err: %v", err)
					}
					chSub.msgChan <- &message{
						natsMsg: natsMsg,
						codec:   options.Codec,
					}
				}
				close(chSub.msgChan)
			}
		}
		go chanHandler()
	}()
	if pendingMsgs < 0 {
		pendingMsgs = 0
	}

	if options.Codec == nil {
		options.Codec = GetDefaultCodec()
	}

	chSub = chanSubscriber{
		subscriber: subscriber{
			options: options,
			log:     client.log,
		},
		mu:          sync.Mutex{},
		natsMsgChan: make(chan *nats.Msg, pendingMsgs),
	}

	if options.Queue == nil {
		if options.WorkGroup == _EMPTY_ {
			chSub.natsSub, err = client.conn.ChanSubscribe(options.Topic, chSub.natsMsgChan)
			return &chSub, err
		}
		chSub.natsSub, err = client.conn.ChanQueueSubscribe(options.Topic, options.WorkGroup, chSub.natsMsgChan)
		return &chSub, err
	}

	if options.Queue.QueueName == _EMPTY_ && options.Queue.QueuePolicy != AEDS_QUEUE_POLICY_UNCHECK {
		return nil, ErrInvalidQueueName
	}

	js, err := client.getJs(options.JsOpts...)
	if err != nil {
		return nil, err
	}
	chSub.js = js

	_, err = getOrCreateStream(js, options.Queue)
	if err != nil {
		return nil, err
	}

	_, err = getOrCreateConsumer(js, options, false)
	if err != nil {
		return nil, err
	}

	natsOpts := subOptsGenerator(options, false)

	if options.WorkGroup == _EMPTY_ {
		chSub.natsSub, err = js.ChanSubscribe(options.Topic, chSub.natsMsgChan, natsOpts...)
		return &chSub, err
	}
	chSub.natsSub, err = js.ChanQueueSubscribe(options.Topic, options.WorkGroup, chSub.natsMsgChan, natsOpts...)
	return &chSub, err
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
	return translateWithAedsError(err)
}
func (client *eventBusClient) GetQueueInfo(queue string) (string, error) {
	js, err := client.conn.JetStream()
	if err != nil {
		return "", err
	}
	info, err := js.StreamInfo(queue)
	if err != nil {
		return "", err
	}
	bInfo, err := json.Marshal(info)
	if err != nil {
		return "", err
	}
	return string(bInfo), nil
}

func (client *eventBusClient) DeleteQueueMsg(queue string, seq uint64) error {
	js, err := client.conn.JetStream()
	if err != nil {
		return err
	}
	err = js.DeleteMsg(queue, seq)
	if err != nil {
		return err
	}
	return nil
}

func Open(options *Options) (EventBusClient, error) {
	if options.Log == nil {
		options.Log = getDefaultLogger(options.LogLevel)
	} else {
		options.Log.Level(options.LogLevel)
	}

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
		natsOpts = append(natsOpts, nats.Token(options.EventBusDialer.Secret))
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
	js, jsErr := connect.JetStream()
	return &eventBusClient{
		conn:    connect,
		options: options,
		js:      js,
		jsErr:   jsErr,
		log:     options.Log,
	}, nil
}
