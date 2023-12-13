package main

import (
	"flag"
	"fmt"
	"github.com/apulisai/sdk/go-utils/aeds"
	logrotate "github.com/apulisai/sdk/go-utils/logmanager"
	"io"
	"os"
)

type Cfg struct {
	Param   logrotate.Parameter
	OrgName string
	Nats    Nats
}

type CfgModifier func(*Cfg) // TODO: opt?

type Nats struct {
	Auth    aeds.AEDS_AUTH_TYPE
	User    string
	Secret  string
	Connect string
	Driver  string
	SslMode string
}

func parseFromFlags() (cfg Cfg) {

	flag.StringVar(&cfg.Param.Filedir, "filedir", logrotate.DirLog, "")
	flag.StringVar(&cfg.Param.Filename, "filename", logrotate.FilenameAppLog, "")
	flag.StringVar(&cfg.Param.PodName, "podName", "", "")
	flag.IntVar(&cfg.Param.MaxSize, "maxSize", 100, "")
	flag.IntVar(&cfg.Param.MaxBackups, "maxBackups", 10, "")
	flag.IntVar(&cfg.Param.MaxAge, "maxAge", 365, "")
	flag.BoolVar(&cfg.Param.Compress, "compress", false, "")

	flag.StringVar(&cfg.OrgName, "orgName", "apulis", "")

	flag.StringVar(&cfg.Nats.Connect, "connect", "nats://nats.kube-system:4222", "")
	flag.StringVar((*string)(&cfg.Nats.Auth), "auth", "passwd", "")
	flag.StringVar(&cfg.Nats.User, "user", "apulis", "")
	flag.StringVar(&cfg.Nats.Secret, "secret", "j6Hm57TxpBAoLQXrnnbZ", "") // TODO
	flag.StringVar(&cfg.Nats.Driver, "driver", "nats", "")
	flag.StringVar(&cfg.Nats.SslMode, "sslMode", "false", "")

	flag.Parse()
	return
}

func parseFromEnv(cfg *Cfg) {
	if len(cfg.OrgName) == 0 {
		cfg.OrgName = os.Getenv("AILAB_ORG_NAME")
	}
	if len(cfg.Param.PodName) == 0 {
		cfg.Param.PodName = os.Getenv("POD_NAME")
	}

	if len(cfg.Nats.Connect) == 0 {
		cfg.Nats.Connect = os.Getenv("APULIS_NATS_CONNECT")
	}
	if len(cfg.Nats.Connect) > 0 {
		cfg.Nats.Auth = aeds.AEDS_AUTH_TYPE(os.Getenv("APULIS_NATS_AUTH"))
		cfg.Nats.User = os.Getenv("APULIS_NATS_USER")
		cfg.Nats.Secret = os.Getenv("APULIS_NATS_SECRET")
		cfg.Nats.Driver = os.Getenv("APULIS_NATS_DRIVER")
		cfg.Nats.SslMode = os.Getenv("APULIS_NATS_SSLMODE")
	}
}

func fillInDefault(cfg *Cfg) {
	if len(cfg.Param.PodName) == 0 {
		cfg.Param.PodName = "unknown-pod"
	}
}

func main() {
	Main(nil)
}

func Main(cm CfgModifier) {
	param := parseFromFlags()
	parseFromEnv(&param)
	fillInDefault(&param)

	initLog()
	furtherProcessCfg(&param, cm)
	work(param, os.Stdin)
}

func initLog() {

	// 这是程序本身的日志配置
	// TODO: 获取配置
	var warn error
	logger, warn = initLogger(&LogConfig{
		WriteFile:  true,
		FileDir:    logrotate.DirLog, // TODO: 参数配置
		FileName:   logrotate.FilenameSelfLog,
		Level:      0,
		MaxSize:    100,
		MaxAge:     365,
		MaxBackups: 10,
	})
	if warn != nil {
		fmt.Printf("initLogger error: %+v\n", warn)
	}
}

func furtherProcessCfg(cfg *Cfg, m CfgModifier) {
	logger.Infof("param received: %+v", *cfg)
	if m != nil {
		m(cfg)
	}
	logger.Infof("after cfg is modified: %+v", *cfg)
}

func work(cfg Cfg, reader io.Reader) {
	logrotate.Logrotate(cfg.Param, reader)
}
