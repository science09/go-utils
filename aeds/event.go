package aeds

import (
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"log"
	"strings"
	"time"
)

type AEDS_EVENT_CONTENTTYPE string
type AEDS_TOPIC_BUILDER string

// extension json field name
const (
	AEDS_EVENT_BUS_NAME    = "aedseventbusname"
	AEDS_EVENT_CLUSTER_ID  = "aedsclusterid"
	AEDS_EVENT_ORGNAZATION = "aedsorgnization"
)

const (
	// default json structured data
	AEDS_EVENT_CONTENT_JSON AEDS_EVENT_CONTENTTYPE = "application/json"
	// xml structured data
	AEDS_EVENT_CONTENT_XML AEDS_EVENT_CONTENTTYPE = "application/xml"
	// protobuf binary data
	AEDS_EVENT_CONTENT_PROTOBUF AEDS_EVENT_CONTENTTYPE = "application/x-protobuf"
	// text string
	AEDS_EVENT_CONTENT_TEXT AEDS_EVENT_CONTENTTYPE = "text/plain"
	// binary data
	AEDS_EVENT_CONTENT_BINARY AEDS_EVENT_CONTENTTYPE = "application/octet-stream"
)

// Event
/*
     Event is the basic structure defined for this sdk to be used as data passed from producers to consumers .
     AEDS wraps events as specific proto bindings based on well-known MQ like systems : nats,rabbitmq,kafka etc ,
user event specific payload is wrapped as binary bytes within the data fields defined in `Event.data` .
     Users can use their own encoders and decoders to do marshal and unmarhal between in-memory object and bytes .
     Of course `json` is the most commonly used format and conform to cloudevents specification completely .
     But you can chose to use other formats to transfer data more effectively from producers to consumers as you like ,
this may not conform to cloudevent ,but if both producers and consumers use this sdk,the detail will no need to be concerned .
*/
type Event struct {
	/* required fields: conform to cloud events
	             source:   identify producer module name , id etc
		         id:       unique identifier by this producer
		         type:     message Topic
	*/
	Source string
	ID     string
	Type   string
	// following fields optional: conform to cloudevents
	Subject string
	// if not set will use time.Now()
	Time time.Time

	DataSchema string
	// indicate payload contenttype: conform to MIME , support json,text,binary
	DataContentType AEDS_EVENT_CONTENTTYPE
	// user payload
	Data []byte

	// extension for cloudevents: identify original event bus connector address
	// should be set by business level wrapper
	AEDSEventBusName string
	AEDSClusterId    string
	AEDSOrganization string
	// header info ,like "key1=value0,value1;key2=velue2"
	AEDSEventMeta string
}

func NewEvent() *Event {
	return &Event{
		Time: time.Now(),
	}
}

func (evt *Event) Topic() string {
	return evt.Type
}

func (evt *Event) SetTopic(topic string) *Event {
	evt.Type = topic
	return evt
}

func (evt *Event) SetSource(source string) *Event {
	evt.Source = source
	return evt
}
func (evt *Event) SetSourceId(id string) *Event {
	evt.ID = id
	return evt
}
func (evt *Event) SetSubject(subj string) *Event {
	evt.Subject = subj
	return evt
}

// user set timestamp
func (evt *Event) SetTimestamp(t time.Time) *Event {
	evt.Time = t
	return evt
}

// use json.Encode as user data encoder
func (evt *Event) SetData(data interface{}, schema string) *Event {
	var err error
	if evt.Data, err = json.Marshal(data); err != nil {
		log.Printf("aeds marshal json error:%+v !", err)
		return nil
	}
	evt.DataSchema = schema
	evt.DataContentType = AEDS_EVENT_CONTENT_JSON
	return evt
}

// use xml.Encode as user data encoder
func (evt *Event) SetDataXML(data interface{}, schema string) *Event {
	var err error
	if evt.Data, err = xml.Marshal(data); err != nil {
		log.Printf("aeds marshal xml error:%+v !", err)
		return nil
	}
	evt.DataSchema = schema
	evt.DataContentType = AEDS_EVENT_CONTENT_XML
	return evt
}

// use proto.Encode as user data encoder
func (evt *Event) SetDataProtobuf(data proto.Message, schema string, useProtoJson bool) *Event {
	var err error
	if !useProtoJson {
		if evt.Data, err = proto.Marshal(data); err != nil {
			log.Fatalf("aeds marshal protobuf error:%+v !", err)
			return nil
		}
		evt.DataContentType = AEDS_EVENT_CONTENT_PROTOBUF
	} else {
		if evt.Data, err = protojson.Marshal(data); err != nil {
			log.Fatalf("aeds marshal protojson error:%+v !", err)
			return nil
		}
		evt.DataContentType = AEDS_EVENT_CONTENT_JSON
	}
	if len(schema) == 0 {
		evt.DataSchema = string(data.ProtoReflect().Descriptor().FullName())
	} else {
		evt.DataSchema = schema
	}
	return evt
}

func (evt *Event) SetText(data string) *Event {
	evt.Data = []byte(data)
	evt.DataContentType = AEDS_EVENT_CONTENT_TEXT
	evt.DataSchema = ""
	return evt
}

func (evt *Event) SetBinary(data []byte) *Event {
	evt.Data = data
	evt.DataContentType = AEDS_EVENT_CONTENT_BINARY
	evt.DataSchema = ""
	return evt
}

// user specific encoding
func (evt *Event) SetCustomData(data []byte, schema string, contenttype AEDS_EVENT_CONTENTTYPE) *Event {
	evt.Data = data
	evt.DataContentType = contenttype
	evt.DataSchema = schema
	return evt
}
func (evt *Event) AddHeaderMeta(key string, values []string) *Event {
	if evt.AEDSEventMeta == "" {
		evt.AEDSEventMeta = fmt.Sprintf("%s=%s", key, strings.Join(values, ","))
	} else {
		evt.AEDSEventMeta += fmt.Sprintf(";%s=%s", key, strings.Join(values, ","))
	}
	return evt
}

func (evt *Event) IsUserDataJson() bool {
	return evt.DataContentType == AEDS_EVENT_CONTENT_JSON
}
func (evt *Event) IsUserDataText() bool {
	return evt.DataContentType == AEDS_EVENT_CONTENT_TEXT
}
func (evt *Event) IsUserDataBinary() bool {
	return evt.DataContentType == AEDS_EVENT_CONTENT_BINARY
}
func (evt *Event) IsUserDataXml() bool {
	return evt.DataContentType == AEDS_EVENT_CONTENT_XML
}
func (evt *Event) IsUserDataProtobuf() bool {
	return evt.DataContentType == AEDS_EVENT_CONTENT_PROTOBUF
}

// use json.Decode as user data decoder
func (evt *Event) FetchData(data interface{}) error {
	if !evt.IsUserDataJson() {
		return errors.New("event payload contenttype is not json !!!")
	}
	return json.Unmarshal(evt.Data, data)
}

// use xml.Decode as user data decoder
func (evt *Event) FetchDataXml(data interface{}) error {
	if !evt.IsUserDataXml() {
		return errors.New("event payload contenttype is not xml !!!")
	}
	return xml.Unmarshal(evt.Data, data)
}

// use proto.Decode as user data decoder
func (evt *Event) FetchDataProtobuf(message proto.Message, schema string) error {
	if len(schema) == 0 {
		schema = string(message.ProtoReflect().Descriptor().FullName())
	}
	if evt.DataSchema != schema {
		return errors.New("event payload protobuf schema mismatch !!!")
	}
	if evt.IsUserDataProtobuf() {
		return proto.Unmarshal(evt.Data, message)
	} else if evt.IsUserDataJson() {
		return protojson.Unmarshal(evt.Data, message)
	} else {
		return errors.New("event payload contenttype is not protobuf !!!")
	}
}

// use proto.Decode as user data decoder
// fetch as string
func (evt *Event) FetchText() (string, error) {
	if !evt.IsUserDataText() {
		return "", errors.New("event payload contenttype is not text !!!")
	}
	return string(evt.Data), nil
}

// fetch as binary
func (evt *Event) FetchBinary() ([]byte, error) {
	if !evt.IsUserDataBinary() {
		return nil, errors.New("event payload contenttype is not binary !!!")
	}
	return evt.Data, nil
}

// helper function to build hirarchy topics
func TopicBuilder() *AEDS_TOPIC_BUILDER {
	topic := ""
	return (*AEDS_TOPIC_BUILDER)(&topic)
}
func (topic *AEDS_TOPIC_BUILDER) Add(token string) *AEDS_TOPIC_BUILDER {
	if len(*topic) == 0 {
		*topic = AEDS_TOPIC_BUILDER(token)
	} else {
		*topic += AEDS_TOPIC_BUILDER("." + token)
	}
	return topic
}

// match single any token
func (topic *AEDS_TOPIC_BUILDER) AddAny() *AEDS_TOPIC_BUILDER {
	if len(*topic) == 0 {
		*topic = AEDS_TOPIC_BUILDER("*")
	} else {
		*topic += AEDS_TOPIC_BUILDER(".*")
	}
	return topic
}

// match all tokens left
func (topic *AEDS_TOPIC_BUILDER) AddAll() string {
	if len(*topic) == 0 {
		return ">"
	} else {
		return string(*topic) + ".>"
	}
}
func (topic *AEDS_TOPIC_BUILDER) Topic() string {
	return string(*topic)
}

// user can chose to decode buffer as your own decoder directly according to DataSchema & DataContentType fields
