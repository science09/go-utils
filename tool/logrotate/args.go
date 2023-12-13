package logrotate

import (
	"flag"
	"github.com/apulisai/sdk/go-utils/aeds"
	logrotate "github.com/apulisai/sdk/go-utils/logmanager"
	"os"
)

func parseLogRotateFromFlags(cfg *Cfg) {

	flag.StringVar(&cfg.Param.Filedir, "filedir", logrotate.DirLog, "")
	flag.StringVar(&cfg.Param.Filename, "filename", logrotate.FilenameAppLog, "")
	flag.StringVar(&cfg.Param.PodName, "podName", "", "")
	flag.IntVar(&cfg.Param.MaxSize, "maxSize", 100, "")
	flag.IntVar(&cfg.Param.MaxBackups, "maxBackups", 10, "")
	flag.IntVar(&cfg.Param.MaxAge, "maxAge", 365, "")
	flag.BoolVar(&cfg.Param.Compress, "compress", false, "")

}

func ParseNatsFromFlags(cfg *Cfg) {

	flag.StringVar(&cfg.OrgName, "orgName", "apulis", "")

	flag.StringVar(&cfg.Nats.Connect, "connect", "nats://nats.kube-system:4222", "")
	flag.StringVar((*string)(&cfg.Nats.Auth), "auth", "passwd", "")
	flag.StringVar(&cfg.Nats.User, "user", "apulis", "")
	flag.StringVar(&cfg.Nats.Secret, "secret", "123", "") // j6Hm57TxpBAoLQXrnnbZ", "") // TODO
	flag.StringVar(&cfg.Nats.Driver, "driver", "nats", "")
	flag.StringVar(&cfg.Nats.SslMode, "sslMode", "false", "")

	return
}

func parseFromFlags(cfg *Cfg) {
	parseLogRotateFromFlags(cfg)
	ParseNatsFromFlags(cfg)
	flag.Parse()
	return
}

func ParseLogRotateFromEnv(cfg *Cfg) {
	if len(cfg.Param.PodName) == 0 {
		cfg.Param.PodName = os.Getenv("POD_NAME")
	}
}

func ParseNatsFromEnv(cfg *Cfg) {

	if len(cfg.Nats.Connect) == 0 {
		cfg.Nats.Connect = os.Getenv("APULIS_NATS_CONNECT")

		cfg.Nats.Auth = aeds.AEDS_AUTH_TYPE(os.Getenv("APULIS_NATS_AUTH"))
		cfg.Nats.User = os.Getenv("APULIS_NATS_USER")
		cfg.Nats.Secret = os.Getenv("APULIS_NATS_SECRET")
		cfg.Nats.Driver = os.Getenv("APULIS_NATS_DRIVER")
		cfg.Nats.SslMode = os.Getenv("APULIS_NATS_SSLMODE")
	}
}

func parseFromEnv(cfg *Cfg) {

	if len(cfg.OrgName) == 0 {
		cfg.OrgName = os.Getenv("AILAB_ORG_NAME")
	}

	ParseLogRotateFromEnv(cfg)
	ParseNatsFromEnv(cfg)
}

func fillInDefault(cfg *Cfg) {
	if len(cfg.Param.PodName) == 0 {
		cfg.Param.PodName = "unknown-pod"
	}
}
