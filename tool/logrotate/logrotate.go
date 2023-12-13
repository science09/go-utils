package logrotate

import (
	"fmt"
	"github.com/apulisai/sdk/go-utils/aeds"
	logrotate "github.com/apulisai/sdk/go-utils/logmanager"
	"github.com/apulisai/sdk/go-utils/tool/logrotate/notifier"
	"io"
	"os"
	"time"
)

type Cfg struct {
	OrgName string

	Param logrotate.Parameter

	Nats Nats

	// log config for this tool
	Log LogCfg
}

type Nats struct {
	Auth    aeds.AEDS_AUTH_TYPE
	User    string
	Secret  string
	Connect string
	Driver  string
	SslMode string
}

type LogCfg struct {
	Dir      string
	Filename string
}

func Main() {

	var param Cfg
	parseFromFlags(&param)
	parseFromEnv(&param)
	fillInDefault(&param)

	initLog(param.Log)
	initNotifier(param)

	param.Param.NewLineCallback = Notify
	param.Param.FinCallback = NotifyImmediately

	work(param, os.Stdin)

	stopNotifier()
}

func initNotifier(cfg Cfg) {
	if nats := cfg.Nats; len(nats.Connect) > 0 {
		options := aeds.Options{
			EventBusDialer: aeds.EventBusDialer{
				Auth:    nats.Auth,    // "passwd",
				User:    nats.User,    // "apulis",
				Secret:  nats.Secret,  // "j6Hm57TxpBAoLQXrnnbZ",
				Connect: nats.Connect, // "nats://192.168.0.58:30021",  "nats://nats.kube-system:4222",
				Driver:  nats.Driver,  // "nats",
				SslMode: nats.SslMode, // "false",
			},
			ProtoJson: true,
			Timeout:   time.Second * 10,
			Handler:   nil,
			Log:       nil,
			LogLevel:  0,
		}
		notifier.GetNotifierManager().RegisterNotifier(cfg.OrgName, &options)
	}
}

func stopNotifier() {
	notifier.GetNotifierManager().Clear()
}

func initLog(logCfg LogCfg) {

	if len(logCfg.Dir) == 0 {
		logCfg.Dir = logrotate.DirLog
	}
	if len(logCfg.Filename) == 0 {
		logCfg.Filename = logrotate.FilenameSelfLog
	}

	// 这是程序本身的日志配置
	// TODO: 获取配置
	var warn error
	logger, warn = initLogger(&LogConfig{
		WriteFile:  true,
		FileDir:    logCfg.Dir,
		FileName:   logCfg.Filename,
		Level:      0,
		MaxSize:    100,
		MaxAge:     365,
		MaxBackups: 10,
	})
	if warn != nil {
		fmt.Printf("initLogger error: %+v\n", warn)
	}
}

func work(cfg Cfg, reader io.Reader) {
	logrotate.Logrotate(cfg.Param, reader)
}
