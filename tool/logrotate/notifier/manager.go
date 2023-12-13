package notifier

import (
	"github.com/apulisai/sdk/go-utils/aeds"
	"github.com/apulisai/sdk/go-utils/logging"
)

type AsyncWSNotifierManager struct {
	notifiers map[string]*AsyncWSNotifier
}

func (m *AsyncWSNotifierManager) RegisterNotifier(orgName string, opts *aeds.Options) {
	notifier := &AsyncWSNotifier{
		notify: make(chan *NotifierData, 200),
	}
	notifier.Start(orgName, opts)
	m.notifiers[orgName] = notifier
}

func (m *AsyncWSNotifierManager) Notify(data *NotifierData) {
	orgName := data.Ctx.OrgName
	if n, ok := m.notifiers[orgName]; ok {
		n.Notify(data)
	} else {
		logging.Warn().Str("orgName", orgName).Interface("data", data).Msg("publish ws notification: notifier not registered")
	}
}

func (m *AsyncWSNotifierManager) Clear() {
	for _, n := range m.notifiers {
		n.Stop()
	}
}

var notifierManager *AsyncWSNotifierManager

func init() {
	notifierManager = &AsyncWSNotifierManager{
		notifiers: make(map[string]*AsyncWSNotifier),
	}
}

func GetNotifierManager() *AsyncWSNotifierManager {
	return notifierManager
}
