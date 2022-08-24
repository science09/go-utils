package base

import (
	"fmt"
	natsserver "github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"
	"os"
	"time"
)

var natsCli *nats.Conn
var stop chan int

type NatsEvent struct {
	Type string                 `json:"type"`
	Data map[string]interface{} `json:"data"`
}

func InitNatsCli() {
	url := "nats://127.0.0.1:4222"
	nc, err := nats.Connect(url)
	if err != nil {
		fmt.Println(err)
		return
	}
	natsCli = nc
	fmt.Println("Nats Cli Status: ", nc.Status())
}

func NatsServer() *natsserver.Server {
	opts := &natsserver.Options{
		Host:           "127.0.0.1",
		Port:           4222,
		JetStream:      true,
		NoSigs:         true,
		NoLog:          true,
		MaxControlLine: 4096,
		StoreDir:       "/home/kong/nats/go_test",
	}

	server, err := natsserver.NewServer(opts)
	if err != nil {
		fmt.Println(fmt.Sprintf("Failed to config server err: %v", err))
		return nil
	}

	err = natsserver.Run(server)
	if err != nil {
		fmt.Println(fmt.Sprintf("Failed to run server err: %v", err))
		return nil
	}

	addr := server.Addr()
	fmt.Println("Nats server start.", addr)
	return server
}

func CloseServer(s *natsserver.Server) {
	fmt.Println("close server")
	if s == nil {
		return
	}
	var storeDir string
	if config := s.JetStreamConfig(); config != nil {
		storeDir = config.StoreDir
	}
	s.Shutdown()
	if storeDir != "" {
		os.RemoveAll(storeDir)
	}
	s.WaitForShutdown()
}

func getCli() (*nats.Conn, error) {
	nc, err := nats.Connect(nats.DefaultURL)
	if err != nil {
		fmt.Println(err)
		return nil, err
	}
	return nc, nil
}

func GetCli() *nats.Conn {
	return natsCli
}

func PubSubTest() {
	subject := "PubSubTest"

	for i := 0; i < 3; i++ {
		subIndex := i + 1
		go func(subIndex int) {
			fmt.Println(fmt.Sprintf("subCli-%d start", subIndex))

			subCli, err := getCli()
			if err != nil {
				fmt.Println(fmt.Sprintf("subCli-%d err: %v", subIndex, err))
				return
			}
			defer subCli.Close()

			sub, err := subCli.Subscribe(subject, func(m *nats.Msg) {
				fmt.Println(fmt.Sprintf("subCli-%d received a msg: %s", subIndex, string(m.Data)))
			})
			time.Sleep(10 * time.Second)
			sub.Unsubscribe()
			sub.Drain()
		}(subIndex)
	}
	pubCli, err := getCli()
	if err != nil {
		fmt.Println(fmt.Sprintf("pubCli err: %v", err))
		return
	}
	defer pubCli.Close()

	time.Sleep(1 * time.Second)

	for i := 0; i < 5; i++ {
		err = pubCli.Publish(subject, []byte(fmt.Sprintf("test msg %d", i+1)))
		if err != nil {
			fmt.Println(fmt.Sprintf("pub msg err: %v", err))
		}
		time.Sleep(1 * time.Second)
	}

	time.Sleep(10 * time.Second)
}

func ReqRepTest() {
	subject := "ReqRepTest"
	for i := 0; i < 3; i++ {
		subIndex := i + 1
		go func(subIndex int) {
			fmt.Println(fmt.Sprintf("subCli-%d start", subIndex))

			subCli, err := getCli()
			if err != nil {
				fmt.Println(fmt.Sprintf("subCli-%d err: %v", subIndex, err))
				return
			}
			defer subCli.Close()

			sub, err := subCli.Subscribe(subject, func(m *nats.Msg) {
				fmt.Println(fmt.Sprintf("subCli-%d received a msg: %s", subIndex, string(m.Data)))
				if string(m.Data) == fmt.Sprintf("%d", subIndex) {
					err = m.Respond([]byte(fmt.Sprintf("subCli-%d alive", subIndex)))
					if err != nil {
						fmt.Println(fmt.Sprintf("subCli-%d reply err: %v", subIndex, err))
					}
				}
			})
			time.Sleep(10 * time.Second)
			sub.Unsubscribe()
			sub.Drain()
		}(subIndex)
	}

	reqCli, err := getCli()
	if err != nil {
		fmt.Println(fmt.Sprintf("reqCli err: %v", err))
		return
	}
	defer reqCli.Close()

	time.Sleep(1 * time.Second)

	for i := 0; i < 5; i++ {
		msg, err := reqCli.Request(subject, []byte(fmt.Sprintf("%d", i+1)), 1*time.Second)
		if err != nil {
			fmt.Println(fmt.Sprintf("req for subCli-%d receive none replys, err: %v", i+1, err))
			continue
		}
		fmt.Println(fmt.Sprintf("req for subCli-%d receive a reply: %s", i+1, string(msg.Data)))
		time.Sleep(1 * time.Second)
	}

	time.Sleep(10 * time.Second)
}

func QueueTest() {
	subject := "QueueTest"
	for i := 0; i < 3; i++ {
		subIndex := i + 1
		go func(subIndex int) {
			fmt.Println(fmt.Sprintf("subCli-%d start", subIndex))

			subCli, err := getCli()
			if err != nil {
				fmt.Println(fmt.Sprintf("subCli-%d err: %v", subIndex, err))
				return
			}
			defer subCli.Close()
			sub, err := subCli.QueueSubscribe(subject, "default", func(m *nats.Msg) {
				fmt.Println(fmt.Sprintf("subCli-%d received a msg: %s", subIndex, string(m.Data)))
				err = m.Respond([]byte(fmt.Sprintf("subCli-%d answer", subIndex)))
				if err != nil {
					fmt.Println(fmt.Sprintf("subCli-%d reply err: %v", subIndex, err))
				}
			})
			time.Sleep(60 * time.Second)
			sub.Unsubscribe()
			sub.Drain()
		}(subIndex)
	}

	reqCli, err := getCli()
	if err != nil {
		fmt.Println(fmt.Sprintf("reqCli err: %v", err))
		return
	}
	defer reqCli.Close()

	time.Sleep(1 * time.Second)

	for i := 0; i < 10; i++ {
		msg, err := reqCli.Request(subject, []byte(fmt.Sprintf("%d", i+1)), 1*time.Second)
		if err != nil {
			fmt.Println(fmt.Sprintf("req for subCli-%d receive none replys, err: %v", i+1, err))
			continue
		}
		fmt.Println(fmt.Sprintf("subCli-%d receive a reply: %s", i+1, string(msg.Data)))
		time.Sleep(1 * time.Second)
	}

	time.Sleep(10 * time.Second)
}

func StreamTest() {
	name := "StreamTest"
	consumerName := "TEST"
	subjects := "StreamTest.*"
	subject := "StreamTest.test"

	pubCli, err := getCli()
	if err != nil {
		fmt.Println(fmt.Sprintf("pubCli err: %v", err))
		return
	}
	defer pubCli.Close()
	time.Sleep(1 * time.Second)

	pubJs, err := pubCli.JetStream()
	if err != nil {
		fmt.Println(fmt.Sprintf("pubCli get jetStream err: %v", err))
		return
	}

	stream, err := pubJs.AddStream(&nats.StreamConfig{
		Name:              name,
		Description:       "test",
		Subjects:          []string{subjects},
		Retention:         nats.WorkQueuePolicy,
		MaxConsumers:      1 << 4,
		MaxMsgs:           1 << 10,
		MaxBytes:          1 << 20,
		Discard:           nats.DiscardOld,
		MaxAge:            24 * time.Hour,
		MaxMsgsPerSubject: 1 << 4,
		MaxMsgSize:        1 << 10,
		Storage:           nats.FileStorage,
		Replicas:          0,
		NoAck:             false,
		Template:          "",
		Duplicates:        1 * time.Minute,
		Placement:         nil,
		Mirror:            nil,
		Sources:           nil,
		Sealed:            false,
		DenyDelete:        false,
		DenyPurge:         false,
		AllowRollup:       false,
		RePublish:         nil,
	})
	if err != nil {
		fmt.Println(fmt.Sprintf("add stream err: %v", err))
		return
	}
	fmt.Println(fmt.Sprintf("%+v", stream))

	consumer, err := pubJs.AddConsumer(name, &nats.ConsumerConfig{
		Durable:       consumerName,
		Description:   "",
		DeliverPolicy: nats.DeliverAllPolicy,
		OptStartSeq:   0,
		OptStartTime:  nil,
		AckPolicy:     nats.AckExplicitPolicy,
		AckWait:       0,
		MaxDeliver:    3,
	})
	if err != nil {
		fmt.Println(fmt.Sprintf("add %s consumer err: %v", consumerName, err))
		return
	}
	fmt.Println(fmt.Sprintf("%s consumer: %v", consumerName, consumer))

	for i := 0; i < 3; i++ {
		subIndex := i + 1
		go func(subIndex int) {
			subCliName := fmt.Sprintf("subCli-%d", subIndex)
			fmt.Println(fmt.Sprintf("%s start", subCliName))

			subCli, err := getCli()
			if err != nil {
				fmt.Println(fmt.Sprintf("%s err: %v", subCliName, err))
				return
			}
			defer subCli.Close()

			subJs, err := subCli.JetStream()
			if err != nil {
				fmt.Println(fmt.Sprintf("%s get jetStream err: %v", subCliName, err))
				return
			}
			sub, err := subJs.PullSubscribe(subject, consumerName, nats.BindStream(name))
			if err != nil {
				fmt.Println(fmt.Sprintf("%s failed to sub, err: %v", subCliName, err))
			}
			defer sub.Drain()
			for {
				msgs, err := sub.Fetch(1)
				if err != nil {
					fmt.Println(fmt.Sprintf("%s in %s fetch err: %v", subCliName, consumerName, err))
					time.Sleep(time.Second)
					continue
				}
				fmt.Println(fmt.Sprintf("%s in %s received a msg: %s", subCliName, consumerName, string(msgs[0].Data)))
				err = msgs[0].Ack()
				if err != nil {
					fmt.Println(fmt.Sprintf("%s in %s ack err: %v", subCliName, consumerName, err))
				}
			}
		}(subIndex)
	}

	for i := 0; i < 200; i++ {
		_, err = pubJs.Publish(subject, []byte(fmt.Sprintf("msg %d", i+1)))
		if err != nil {
			fmt.Println(fmt.Sprintf("pub msg %d err: %v", i+1, err))
			continue
		}
	}

	time.Sleep(30 * time.Second)
}
