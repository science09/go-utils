package writer

import (
	"github.com/gocarina/gocsv"
	"github.com/pkg/errors"
	"os"
)

type Offset struct {
	PodName  string `csv:"podName"`
	Filename string `csv:"filename"`
	Fin      bool   `csv:"fin"` // TODO: 待移除
	LineNo   int    `csv:"lineNo"`
	Offset   int    `csv:"offset"`
}

type Offsets []*Offset

func InitHeaders(indexFilepath string) (err error) {

	file, err := os.OpenFile(indexFilepath, os.O_WRONLY|os.O_CREATE|os.O_APPEND, os.ModePerm)
	if err != nil {
		err = errors.Wrapf(err, "filepath: %s", indexFilepath)
		return
	}
	defer file.Close()

	bytes, err := gocsv.MarshalString(&Offsets{})
	if err != nil {
		err = errors.Wrapf(err, "filepath: %s", indexFilepath)
		return
	}

	_, err = file.WriteString(bytes)
	if err != nil {
		err = errors.Wrapf(err, "WriteString, filepath: %s", indexFilepath)
		return
	}

	return
}

func AppendOffset(indexFilepath string, offsets Offsets) (err error) {

	file, err := os.OpenFile(indexFilepath, os.O_WRONLY|os.O_CREATE|os.O_APPEND, os.ModePerm)
	if err != nil {
		err = errors.Wrapf(err, "filepath: %s", indexFilepath)
		return
	}
	defer file.Close()

	bytes, err := gocsv.MarshalStringWithoutHeaders(&offsets)
	if err != nil {
		err = errors.Wrapf(err, "filepath: %s", indexFilepath)
		return
	}

	_, err = file.WriteString(bytes)
	if err != nil {
		err = errors.Wrapf(err, "WriteString, filepath: %s", indexFilepath)
		return
	}

	return
}
