package logmanager

import (
	"github.com/pkg/errors"
	"io"
	"os"
)

func WriteFile(filename string, data []byte, perm os.FileMode) (err error) {
	defer func() {
		if err != nil {
			err = errors.Wrapf(err, "filename: %s", filename)
		}
	}()

	f, err := os.OpenFile(filename, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, perm)
	if err != nil {
		return
	}
	n, err := f.Write(data)
	if err == nil && n < len(data) {
		err = io.ErrShortWrite
	}
	if err1 := f.Close(); err == nil {
		err = err1
	}
	return err
}

func IsPathExisted(path string) (bool, error) {
	_, err := os.Lstat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		} else {
			return false, err
		}
	}
	return true, nil
}
