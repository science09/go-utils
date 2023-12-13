package logrotate

import (
	"github.com/sirupsen/logrus"
	"gopkg.in/natefinch/lumberjack.v2"
	"io"
	"os"
	"path"
)

type LogConfig struct {
	WriteFile bool
	FileDir   string
	FileName  string
	Level     int
	// default 100 MB
	MaxSize int
	// days of 24 hours
	MaxAge     int
	MaxBackups int
}

var logger *logrus.Logger

func initLogger(conf *LogConfig) (logger *logrus.Logger, err error) {

	logger = logrus.New()

	if conf.Level != int(logrus.PanicLevel) {
		logger.Level = logrus.Level(conf.Level)
	}

	if conf.WriteFile {

		if _, err := os.Stat(conf.FileDir); os.IsNotExist(err) {
			if err = os.Mkdir(conf.FileDir, 0750); err != nil {
				return nil, err
			}
		}

		//@add support for log files split according to file size
		if conf.MaxSize > 0 {
			spliter := &lumberjack.Logger{
				Filename:   path.Join(conf.FileDir, conf.FileName),
				MaxSize:    conf.MaxSize, // megabytes
				MaxBackups: conf.MaxBackups,
				MaxAge:     conf.MaxAge, // days
				Compress:   false,       // disabled by default
			}
			logger.SetOutput(io.MultiWriter(spliter))

		} else {
			fileName := path.Join(conf.FileDir, conf.FileName)
			if _, err = os.Stat(fileName); os.IsNotExist(err) {
				if _, err = os.Create(fileName); err != nil {
					return
				}
			} else if err != nil {
				return
			}

			writeToFile, err := os.OpenFile(fileName, os.O_APPEND|os.O_WRONLY, os.ModeAppend)
			if err != nil {
				return nil, err
			}

			writers := io.MultiWriter(writeToFile)
			logger.Out = writers
		}
	}

	return
}
