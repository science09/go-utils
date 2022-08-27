package aeds

import (
	"encoding/json"
	"errors"
	"log"
	"time"
)

type AEDS_EVENT_CONTENTTYPE string

const (//extension json field name
	AEDS_EVENT_BUS_NAME   = "aedseventbusname"
	AEDS_EVENT_CLUSTER_ID = "aedsclusterid"
	AEDS_EVENT_ORGNAZATION= "aedsorgnization"
)

const (
	// default json structured data
	AEDS_EVENT_CONTENT_JSON  AEDS_EVENT_CONTENTTYPE = "application/json"
	// text string
	AEDS_EVENT_CONTENT_TEXT  AEDS_EVENT_CONTENTTYPE = "text/plain"
	// binary data
	AEDS_EVENT_CONTENT_BINARY AEDS_EVENT_CONTENTTYPE = "application/octet-stream"
)


type Event struct {
	/* required fields: conform to cloud events
             source:   identify producer module name , id etc
	         id:       unique identifier by this producer
	         type:     message topic
	*/
	Source   string
	ID       string
	Type     string
	//following fields optional: conform to cloudevents
	Subject    string
	//if not set will use time.Now()
	Time time.Time

	DataSchema string
	//indicate payload contenttype: conform to MIME , support json,text,binary
	DataContentType  AEDS_EVENT_CONTENTTYPE
	// user payload
	Data             []byte

	// extension for cloudevents: identify original event bus connector address
	// should be set by business level wrapper
	AEDSEventBusName string
	AEDSClusterId    string
	AEDSOrgnization  string
}

func NewEvent(source,id,eventType string)*Event{
	 if len(source) == 0 || len(id) == 0 || len(eventType) == 0 {
	 	log.Fatalf("invalid event required fields !!!")
	 	return nil
	 }
	 return &Event{
		Source:     source,
		ID:         id,
		Type:       eventType,
		Time:       time.Now(),
	 }
}

func(evt*Event)SetSubject(subj string)*Event{
	 evt.Subject=subj
	 return evt
}
// user set timestamp
func (evt*Event)SetTimestamp(t time.Time)*Event{
	 evt.Time=t
	 return evt
}

// use json.Encode as user data encoder
func (evt*Event)SetData(data interface{},schema string)*Event{
	 evt.Data,_ = json.Marshal(data)
	 evt.DataSchema=schema
	 evt.DataContentType=AEDS_EVENT_CONTENT_JSON
	 return evt
}

func (evt*Event)SetText(data string)*Event{
	 evt.Data = []byte(data)
	 evt.DataContentType=AEDS_EVENT_CONTENT_TEXT
	 evt.DataSchema=""
	 return evt
}

func (evt*Event)SetBinary(data []byte)*Event{
	 evt.Data = data
	 evt.DataContentType=AEDS_EVENT_CONTENT_BINARY
	 evt.DataSchema=""
	 return evt
}
// user specific encoding
func (evt*Event)SetCustomData(data[]byte,schema string,contenttype AEDS_EVENT_CONTENTTYPE)*Event{
	 evt.Data=data
	 evt.DataContentType=contenttype
	 evt.DataSchema=schema
	 return evt
}

func (evt*Event)IsUserDataJson()bool{
	 return evt.DataContentType == AEDS_EVENT_CONTENT_JSON
}
func (evt*Event)IsUserDataText()bool{
     return evt.DataContentType == AEDS_EVENT_CONTENT_TEXT
}
func (evt*Event)IsUserDataBinary()bool{
	 return evt.DataContentType == AEDS_EVENT_CONTENT_BINARY
}

// use json.Decode as user data decoder
func (evt*Event)FetchData(data interface{}) error {
	if !evt.IsUserDataJson(){
		return errors.New("event payload contenttype is not json !!!")
	}
	return json.Unmarshal(evt.Data,data)
}
// fetch as string
func (evt*Event)FetchText() (string,error){
	if !evt.IsUserDataText(){
		return "",errors.New("event payload contenttype is not text !!!")
	}
	return string(evt.Data),nil
}
// fetch as binary
func (evt*Event)FetchBinary()([]byte,error){
	if !evt.IsUserDataBinary(){
		return nil,errors.New("event payload contenttype is not binary !!!")
	}
	return evt.Data,nil
}

// user can chose to decode buffer as your own decoder directly according to DataSchema & DataContentType fields
