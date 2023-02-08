package nats

import (
	"github.com/apulisai/sdk/go-utils/aeds"
	"github.com/nats-io/nats.go"
	"strings"
)

type natsPubError struct {
	e string
}

func (err *natsPubError) Error() string {
	return err.e
}
func (err *natsPubError) Is(e error) bool {
	return e == aeds.ErrStreamCannotWrite
}

// @TODO: get from github nats 2.9.0 tag error source code ???
const (
	// ErrMaxMsgs is returned when we have discard new as a policy and we reached the message limit.
	ErrMaxMsgs = "maximum messages exceeded"
	// ErrMaxBytes is returned when we have discard new as a policy and we reached the bytes limit.
	ErrMaxBytes = "maximum bytes exceeded"
	// ErrMaxMsgsPerSubject is returned when we have discard new as a policy and we reached the message limit per subject.
	ErrMaxMsgsPerSubject = "maximum messages per subject exceeded"

	// JSStreamMaxStreamBytesExceeded stream max bytes exceeds account limit max stream bytes
	JSStreamMaxStreamBytesExceeded = "stream max bytes exceeds account limit max stream bytes"

	// JSStreamMessageExceedsMaximumErr message size exceeds maximum allowed
	JSStreamMessageExceedsMaximumErr = "message size exceeds maximum allowed"
)

func translateWithAedsError(err error) error {
	switch err {
	case nats.ErrStreamNotFound:
		return aeds.ErrStreamNotFound
	default:
		return err
	}
}
func translateWithAedsPubError(err error) error {
	if err == nil {
		return nil
	}
	errMsg := err.Error()
	if strings.HasPrefix(errMsg, "nats: ") {
		errMsg = errMsg[len("nats: "):]
	} else {
		return err
	}
	switch errMsg {
	case ErrMaxMsgs, ErrMaxBytes, ErrMaxMsgsPerSubject, JSStreamMaxStreamBytesExceeded, JSStreamMessageExceedsMaximumErr:
		return &natsPubError{
			e: aeds.ErrStreamCannotWrite.Error() + errMsg,
		}
	default:
		return err
	}
}
