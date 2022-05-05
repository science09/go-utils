///////////////////////////////////////////////////////////////////////////////
//
// Copyright (c) 2019-present ApulisAI Technology (Shenzhen) Incorporated. All Rights Reserved
//
//
// Distributed under the MIT License (http://opensource.org/licenses/MIT)
//
///////////////////////////////////////////////////////////////////////////////

package logging

import (
	"bytes"
	"github.com/rs/zerolog"
	"io"
	"os"
	"runtime"
	"strconv"
	"time"
)

const timeFormat = "2006-01-02 15:04:05"
const trace = "traceId"

var logger zerolog.Logger

func init() {
	zerolog.CallerSkipFrameCount = 3
	zerolog.TimeFieldFormat = timeFormat

	logger = zerolog.New(os.Stdout).With().Logger()
}

func SetOutput(w io.Writer) zerolog.Logger {
	logger = zerolog.New(w).With().Timestamp().Logger()
	return logger
}

func Debug() *zerolog.Event {
	return logger.Debug().Str("time", Timer()).Str(trace, GetGoroutineId()).Str("caller", Caller())
}

func Info() *zerolog.Event {
	return logger.Info().Str("time", Timer()).Str(trace, GetGoroutineId()).Str("caller", Caller())
}

func Warn() *zerolog.Event {
	return logger.Warn().Str("time", Timer()).Str(trace, GetGoroutineId()).Str("caller", Caller())
}

func Error(err error) *zerolog.Event {
	return logger.Err(err).Str("time", Timer()).Str(trace, GetGoroutineId()).Str("caller", Caller())
}

func Fatal() *zerolog.Event {
	return logger.Fatal().Str("time", Timer()).Str(trace, GetGoroutineId()).Str("caller", Caller())
}

//后续接入了链路追踪，可以从ctx里面取出来
func GetGoroutineId() string {
	goroutineId := strconv.FormatUint(GetGID(), 10)
	return goroutineId
}
func GetGID() uint64 {
	b := make([]byte, 64)
	b = b[:runtime.Stack(b, false)]
	b = bytes.TrimPrefix(b, []byte("goroutine "))
	b = b[:bytes.IndexByte(b, ' ')]
	n, _ := strconv.ParseUint(string(b), 10, 64)
	return n
}
func Caller() string {
	pc, _, line, ok := runtime.Caller(2)
	if !ok {
		return ""
	}
	fileName := runtime.FuncForPC(pc).Name()
	funcMsg := fileName + ":" + strconv.Itoa(line)
	return funcMsg
}

func Timer() string {
	return time.Now().Format(timeFormat)
}
