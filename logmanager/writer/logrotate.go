package writer

import (
	"bufio"
	"fmt"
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

	FilenameAppLog  = "app.log"
	FilenameSelfLog = "log_rotate.log"

	FilenameIndexSuffix = ".index"

	EveryLineCountToUpdateIndex = 100
)

func GetIndexFilename(name string) string {
	ext := path.Ext(name)
	onlyName := name[:len(name)-len(ext)]
	return onlyName + FilenameIndexSuffix
}

func TryGetPoFromIndex(name string) (string, bool) {
	ext := path.Ext(name)
	if ext == FilenameIndexSuffix {
		return name[:len(name)-len(ext)], true
	}
	return "", false
}

type Parameter struct {
	// 目标 app 日志的轮转
	Filedir    string
	PodName    string
	Filename   string
	MaxSize    int
	MaxBackups int
	MaxAge     int
	Compress   bool

	NewLineCallback func()
	FinCallback     func()
}

func getIndexFilename(podName string) string {
	ext := path.Ext(podName)
	onlyName := podName[:len(podName)-len(ext)]
	return onlyName + ".index"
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

	indexFilename := getIndexFilename(param.PodName)
	warn := prepareIndex(indexFilename)
	if warn != nil {
		logging.Warn().Msgf("prepareIndex: %+v", warn)
	}

	_, _, warn = rotater.WriteEx(nil) // tricky: write empty to create a file so that we can get its filename
	if warn != nil {
		logging.Warn().Msgf("first writing error: %+v", warn)
	}
	UpdateIndex(indexFilename, param.PodName, rotater.GetFilepath(), false, 0, 0)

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
			UpdateIndex(indexFilename, param.PodName, rotater.GetFilepath(), false, lineCnt, offset)
			lineCnt = 0
			offset = 0
		} else if lineCnt%EveryLineCountToUpdateIndex == 0 {
			UpdateIndex(indexFilename, param.PodName, rotater.GetFilepath(), false, lineCnt, offset)
		}

		if param.NewLineCallback != nil {
			param.NewLineCallback()
		}
	}
	UpdateIndex(indexFilename, param.PodName, rotater.GetFilepath(), true, lineCnt, offset)
	if param.FinCallback != nil {
		param.FinCallback()
	}
	logging.Info().Msgf("logrotate completed")
}

func prepareIndex(indexFilename string) (err error) {
	err = os.MkdirAll(DirLog, os.ModePerm)
	if err != nil {
		return
	}

	p := path.Join(DirLog, indexFilename)
	err = InitHeaders(p)
	if err != nil {
		return
	}

	return
}

func UpdateIndex(indexFilename, podName string, filename string, fin bool, cnt int, offset int) {
	p := path.Join(DirLog, indexFilename)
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
