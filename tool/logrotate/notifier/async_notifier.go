package notifier

import (
	"sync"
	"time"

	"github.com/apulisai/go-business/pkg/wsmsg"
	"github.com/apulisai/sdk/go-utils/aeds"
	aedsimpl "github.com/apulisai/sdk/go-utils/aeds/impl"
	"github.com/apulisai/sdk/go-utils/logging"
)

type AsyncWSNotifier struct {
	notify    chan *NotifierData
	wg        sync.WaitGroup
	wsFactory *wsmsg.WsMsgFactory
	aedsSdk   aeds.EventBusClient
	aedsPub   aeds.Publisher
}

func (d *AsyncWSNotifier) Notify(notify *NotifierData) {
	d.notify <- notify
}

func (d *AsyncWSNotifier) Fetch() *NotifierData {
	return <-d.notify
}

func (d *AsyncWSNotifier) Start(orgName string, options *aeds.Options) {
	sdk, err := aedsimpl.Open(options)
	if err != nil {
		logging.Fatal().Msgf("open aeds connection err: %s", err.Error())
	}
	d.aedsPub, err = sdk.CreatePublisher(aeds.NewPublisherOptions().
		SetSource(Module).
		SetEnableAck(5 * time.Second).
		SetQueueConfig(&aeds.RetentionPolicy{ // bind topics to stream if not exists
			MaxAge:      10 * time.Minute,
			QueuePolicy: aeds.AEDS_QUEUE_POLICY_CREATE,
			QueueName:   "aistudio-web-push-" + Module,
			BindTopics: []string{
				"webpush." + Module + ".>",
			},
		})) // 使用 stream 模式发送消息
	if err != nil {
		sdk.Close()
		logging.Fatal().Msgf("create aeds publisher err: %s", err.Error())
	}
	d.wsFactory = &wsmsg.WsMsgFactory{
		OrgName:  orgName,
		EventBus: "",
		Cluster:  "",
	}
	d.aedsSdk = sdk
	d.wg.Add(1)
	go func() {
		defer d.wg.Done()
		d.Run()
	}()
}

func (d *AsyncWSNotifier) Stop() {
	close(d.notify)
	d.wg.Wait()
	if d.aedsSdk != nil {
		d.aedsSdk.Close()
	}
}

func (d *AsyncWSNotifier) Run() {
	for {
		notify := d.Fetch()
		if notify == nil {
			break
		}
		d.publish(notify)
	}
}

func (d *AsyncWSNotifier) publish(data *NotifierData) error {
	msg := d.wsFactory.New(wsmsg.MakeServiceID("", Module))
	data.SetHeaders(msg)
	data.SetPayload(msg)
	ack := d.aedsPub.Publish(msg.Topic(), msg.ToEvent())
	if err := ack.Error(); err != nil {
		logging.Error(err).Msg("publish ws notification error")
		return err
	}
	logging.Info().Str("jobId", data.Ctx.JobId).Str("topic", msg.Topic()).Interface("payload", data.getPayload()).Msg("publish ws notification success")
	return nil
}
