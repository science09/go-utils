package logrotate

import (
	"flag"
	"fmt"
	logrotate "github.com/apulisai/sdk/go-utils/logmanager"
	"io"
	"os"
)

type Cfg struct {
	Param logrotate.Parameter

	// log config for this tool
	Log LogCfg
}

type LogCfg struct {
	Dir      string
	Filename string
}

type CfgModifier func(*Cfg) // TODO: opt?

func parseFromFlags() (cfg Cfg) {

	flag.StringVar(&cfg.Param.Filedir, "filedir", logrotate.DirLog, "")
	flag.StringVar(&cfg.Param.Filename, "filename", logrotate.FilenameAppLog, "")
	flag.StringVar(&cfg.Param.PodName, "podName", "", "")
	flag.IntVar(&cfg.Param.MaxSize, "maxSize", 100, "")
	flag.IntVar(&cfg.Param.MaxBackups, "maxBackups", 10, "")
	flag.IntVar(&cfg.Param.MaxAge, "maxAge", 365, "")
	flag.BoolVar(&cfg.Param.Compress, "compress", false, "")

	flag.StringVar(&cfg.Param.PodName, "podName", "", "")
	flag.StringVar(&cfg.Param.PodName, "podName", "", "")

	flag.Parse()
	return
}

func parseFromEnv(cfg *Cfg) {
	if len(cfg.Param.PodName) == 0 {
		cfg.Param.PodName = os.Getenv("POD_NAME")
	}
}

func fillInDefault(cfg *Cfg) {
	if len(cfg.Param.PodName) == 0 {
		cfg.Param.PodName = "unknown-pod"
	}

}

func Main(cm CfgModifier) {

	param := parseFromFlags()
	parseFromEnv(&param)
	fillInDefault(&param)

	initLog(param.Log)

	furtherProcessCfg(&param, cm)
	work(param, os.Stdin)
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
