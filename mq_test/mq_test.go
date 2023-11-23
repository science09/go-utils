package rabbit

import (
	"fmt"
	"github.com/apulisai/sdk/go-utils/broker"
	"github.com/apulisai/sdk/go-utils/broker/rabbitmq"
	"github.com/apulisai/sdk/go-utils/logging"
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
		rabbitmq.ExchangeName("hysen2"),
		rabbitmq.DurableExchange(),
	)
	if err := mq_broker.Connect(); err != nil {

		return err
	}

	//@mark: listen job monitor
	topic := fmt.Sprintf("%v", "topic_2")
	if _, err := mq_broker.Subscribe(topic,
		MonitorJobStatus, broker.Queue("test2"), rabbitmq.DurableQueue(), broker.DisableAutoAck(), rabbitmq.AckOnSuccess()); err != nil {
		return err
	}

	return nil
}
func MonitorJobStatus(event broker.Event) error {
	logging.Debug().Interface("event", string(event.Message().Body)).Msg("get msg")
	return nil
}
func stopMQConnector() {
	if mq_broker != nil {
		mq_broker.Disconnect()
	}
}
