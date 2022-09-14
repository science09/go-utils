package nats

import (
	"fmt"
	. "github.com/apulisai/sdk/go-utils/aeds"
	"github.com/nats-io/nats.go"
	"strconv"
	"time"
)

const _EMPTY_ = ""

type message struct {
	natsMsg *nats.Msg
}

func (msg *message) Topic() string {
	// todo
	return msg.natsMsg.Subject
}
func (msg *message) Event() *Event {
	return convertMsg2Event(msg)
}
func (msg *message) Ack() error {
	// todo
	return nil
}
func (msg *message) NAck() error {
	// todo
	return nil
}
func (msg *message) InProgress() error {
	// todo
	return nil
}
func (msg *message) Reply(*Event) error {
	// todo
	return nil
}
func (msg *message) NeedReply() bool {
	// todo
	return false
}
func (msg *message) EventData() (interface{}, error) {
	// todo
	return nil, nil
}
func (msg *message) Timestamp() time.Time {
	// todo
	return time.Now()
}
func (msg *message) Sequence() uint64 {
	// todo
	return 0
}

const (
	EventSource          = "src"
	EventId              = "id"
	EventTime            = "time"
	EventSubject         = "subj"
	EventDataSchema      = "schema"
	EventDataContentType = "cType"
	EventName            = "EBN"
	EventClusterId       = "CID"
	EventOrg             = "ORG"
)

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
	}
}
