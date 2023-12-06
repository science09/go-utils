package rabbit

import (
	"context"
	"fmt"
	"github.com/apulisai/sdk/go-utils/broker"
	"github.com/apulisai/sdk/go-utils/broker/rabbitmq"
	"github.com/apulisai/sdk/go-utils/logging"
	"github.com/google/uuid"
	"testing"
	"time"
)

func TestMQ(t *testing.T) {
	if err := startMQConnector(); err != nil {
		logging.Error(err).Send()
	}
	//defer stopMQConnector()
	for {
		time.Sleep(10 * time.Second)
		fmt.Println("wait msg")

		pushTest()
	}
}

var mq_broker broker.Broker

func startMQConnector() error {

	addr := fmt.Sprintf("amqp://%s:%s@%s:%d", "admin", "jAFp55T1h5zQU9Nr", "192.168.0.22", 30004)
	//@mark: no special orgnization rule now
	//if tenant.GetTenantId() > 1
	{
		addr += "/"
	}
	mq_broker = rabbitmq.NewBroker(
		broker.Addrs(addr),
		rabbitmq.ExchangeName("uuid"),
		rabbitmq.DurableExchange(),
	)
	if err := mq_broker.Connect(); err != nil {

		return err
	}

	if _, err := mq_broker.Subscribe("top1",
		MonitorJobStatus1, broker.Queue("q1"), rabbitmq.DurableQueue(), broker.DisableAutoAck(), rabbitmq.AckOnSuccess()); err != nil {
		return err
	}

	if _, err := mq_broker.Subscribe("top2",
		MonitorJobStatus2, broker.Queue("q2"), rabbitmq.DurableQueue(), broker.DisableAutoAck(), rabbitmq.AckOnSuccess()); err != nil {
		return err
	}

	if _, err := mq_broker.Subscribe("top3",
		MonitorJobStatus3, broker.Queue("q3"), rabbitmq.DurableQueue(), broker.DisableAutoAck(), rabbitmq.AckOnSuccess()); err != nil {
		return err
	}

	return nil
}
func MonitorJobStatus1(event broker.Event) error {
	logging.Debug().Interface("event", string(event.Message().Body)).Msg("get msg 1")
	return nil
}
func MonitorJobStatus2(event broker.Event) error {
	logging.Debug().Interface("event", string(event.Message().Body)).Msg("get msg 2")
	return nil
}
func MonitorJobStatus3(event broker.Event) error {
	logging.Debug().Interface("event", string(event.Message().Body)).Msg("get msg 3")
	return nil
}
func stopMQConnector() {
	if mq_broker != nil {
		mq_broker.Disconnect()
	}
}

func pushTest() {
	m := broker.Message{
		Header: map[string]string{"head": "ok"},
		Body:   []byte(uuid.New().String()),
	}
	err := mq_broker.Publish("top1", &m, broker.PublishContext(context.Background()))
	if err != nil {
		logging.Error(err).Send()
	} else {
		logging.Info().Msg("push a message")
	}

}
