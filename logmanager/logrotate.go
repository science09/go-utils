package logmanager

import (
	"bufio"
	"fmt"
	"github.com/apulisai/sdk/go-utils/aeds"
	"github.com/apulisai/sdk/go-utils/logging"
	logrotate "github.com/apulisai/sdk/go-utils/logrotate"
	"io"
	"os"
	"path"
	"strings"
)

const (
	OutputDir = "/home/AppData/_out_"
	DirLog    = OutputDir + "/.logs"

	FilenameIndex   = "index"
	FilenameAppLog  = "app.log"
	FilenameSelfLog = "log_rotate.log"

	EveryLineCountToUpdateIndex = 100
)

type Parameter struct {
	// 目标 app 日志的轮转
	Filedir    string
	PodName    string
	Filename   string
	MaxSize    int
	MaxBackups int
	MaxAge     int
	Compress   bool

	OrgName string

	Nats Nats

	NewLineCallback func()
	FinCallback     func()
}

type Nats struct {
	Auth    aeds.AEDS_AUTH_TYPE
	User    string
	Secret  string
	Connect string
	Driver  string
	SslMode string
}

func Logrotate(param Parameter, reader io.Reader) {

	rotater := &logrotate.Logger{
		Filename:   path.Join(param.Filedir, param.Filename),
		MaxSize:    param.MaxSize,
		MaxBackups: param.MaxBackups,
		MaxAge:     param.MaxAge,
		Compress:   param.Compress,
	}
	defer func() {
		warn := rotater.Close()
		if warn != nil {
			logging.Warn().Msgf("Close() error: %+v", warn)
		}
	}()

	warn := prepareIndex()
	if warn != nil {
		logging.Warn().Msgf("prepareIndex: %+v", warn)
	}

	_, _, warn = rotater.WriteEx(nil) // tricky: write empty to create a file so that we can get its filename
	if warn != nil {
		logging.Warn().Msgf("first writing error: %+v", warn)
	}
	UpdateIndex(param.PodName, rotater.GetFilepath(), false, 0, 0)

	var lineCnt, offset int
	inputs := bufio.NewScanner(reader)
	for inputs.Scan() {
		line := inputs.Bytes()

		fmt.Printf("%s\n", line) // pass on the log content

		rotated, _, warn := rotater.WriteEx(append(line, '\n'))
		if warn != nil {
			logging.Warn().Msgf("Write(\"%s\") error: %+v", line, warn)
			continue
		}

		lineCnt++
		offset += len(line) + 1
		if rotated {
			UpdateIndex(param.PodName, rotater.GetFilepath(), false, lineCnt, offset)
			lineCnt = 0
			offset = 0
		} else if lineCnt%EveryLineCountToUpdateIndex == 0 {
			UpdateIndex(param.PodName, rotater.GetFilepath(), false, lineCnt, offset)
		}

		if param.NewLineCallback != nil {
			param.NewLineCallback()
		}
	}
	UpdateIndex(param.PodName, rotater.GetFilepath(), true, lineCnt, offset)
	if param.FinCallback != nil {
		param.FinCallback()
	}
	logging.Info().Msgf("logrotate completed")
}

func prepareIndex() (err error) {
	err = os.MkdirAll(DirLog, os.ModePerm)
	if err != nil {
		return
	}

	p := path.Join(DirLog, FilenameIndex)
	err = InitHeaders(p)
	if err != nil {
		return
	}

	return
}

func UpdateIndex(podName string, filename string, fin bool, cnt int, offset int) {
	p := path.Join(DirLog, FilenameIndex)
	warn := UpdateIndexE(p, podName, filename, fin, cnt, offset)
	if warn != nil {
		logging.Warn().Msgf("UpdateIndexE error: %+v, filename: %s, podName: %s, fin: %v, cnt: %d, offset: %d",
			warn, filename, podName, fin, cnt, offset)
	}
}

func UpdateIndexE(indexPath, podName string, logFilepath string, fin bool, cnt int, offset int) (err error) {
	filename := strings.TrimPrefix(logFilepath, DirLog)
	filename = strings.TrimPrefix(filename, "/")
	return AppendOffset(indexPath, Offsets{
		{
			PodName:  podName,
			Filename: filename,
			Fin:      fin,
			LineNo:   cnt,
			Offset:   offset,
		},
	})
}
