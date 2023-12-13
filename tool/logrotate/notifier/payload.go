package notifier

import "github.com/apulisai/go-business/pkg/wsmsg"

type WsPayload struct{}

type Context struct {
	JobId         string
	PodName       string
	OrgName       string
	UserGroupName string
}

type NotifierData struct {
	Ctx    Context
	Action wsmsg.Action
}

func NewNotifierLogData(ctx Context) *NotifierData {
	return &NotifierData{
		Ctx:    ctx,
		Action: ActionNewLog,
	}
}

func (p *NotifierData) SetHeaders(msg *wsmsg.WSMSG) {
	jobCtx := p.Ctx
	msg.AppendTopicModule("logs", jobCtx.JobId).
		TopicAction(p.Action).
		AddScopeExtra("orgName", jobCtx.OrgName).
		AddScopeExtra("userGroupName", jobCtx.UserGroupName).
		AddScopeExtra("podName", jobCtx.PodName).
		AddScopeGroup("*")
}

func (p *NotifierData) SetPayload(msg *wsmsg.WSMSG) {
	msg.SetPayload(p.getPayload())
}

func (p *NotifierData) getPayload() interface{} {
	return WsPayload{}
}
