package utils

import (
	"errors"
	"fmt"
	"github.com/apulisai/sdk/go-utils/logging"
	"io"
	"io/ioutil"
	"os"
	"path/filepath"
	"strconv"
)

func FileExists(path string) bool {

	if _, err := os.Stat(path); err == nil {
		return true

	} else {
		return false
	}
}

func FileSize(path string) int64 {
	fi, err := os.Stat(path)
	if err != nil {
		logging.Error(err).Send()
		return 0
	}

	return fi.Size()
}
func FileIsDir(path string) (bool, error) {
	fi, err := os.Stat(path)
	if err != nil {
		logging.Error(err).Send()
		return false, err
	}

	return fi.IsDir(), nil
}

var BUFFERSIZE int64 = 8 * 1024 * 1024 // 8M

func CopyFile(src, dst string) error {
	sourceFileStat, err := os.Stat(src)
	if err != nil {
		logging.Error(err).Send()
		return err
	}

	if !sourceFileStat.Mode().IsRegular() {
		return fmt.Errorf("%s is not a regular file.", src)
	}

	source, err := os.Open(src)
	if err != nil {
		logging.Error(err).Send()
		return err
	}
	defer source.Close()

	_, err = os.Stat(dst)
	if err == nil {
		return fmt.Errorf("File %s already exists.", dst)
	}
	dir, _ := filepath.Split(dst)
	if dir != "" {
		err = os.MkdirAll(dir, os.ModePerm)
		if err != nil {
			logging.Error(err).Send()
			return err
		}
	}
	destination, err := os.Create(dst)
	if err != nil {
		logging.Error(err).Str("dst", dst).Send()
		return err
	}
	defer func() {
		destination.Close()
		if err != nil {

		}
		sf, err1 := os.Stat(src)
		if err1 == nil { //给原文件相同的权限
			os.Chmod(dst, sf.Mode())
		} else {
			logging.Error(err1).Send()
		}

	}()

	if err != nil {
		panic(err)
	}

	buf := make([]byte, BUFFERSIZE)
	var n int
	for {
		n, err = source.Read(buf)
		if err != nil && err != io.EOF {
			logging.Error(err).Send()
			return err
		}
		if n == 0 {
			break
		}

		if _, err = destination.Write(buf[:n]); err != nil {
			logging.Error(err).Send()
			return err
		}
	}
	logging.Debug().Str("src", src).Str("dst", dst).Msg("copy file success")
	return err
}

func BoolToInt(b bool) int8 {
	if b {
		return 1
	} else {
		return 0
	}
}

func StringToInt(s string) (int, error) {
	i, err := strconv.Atoi(s)
	if err != nil {
		return 0, err
	}

	return i, nil
}

// CopyDir recursively copies a directory tree, attempting to preserve permissions.
// Source directory must exist, destination directory must *not* exist.
// Symlinks are ignored and skipped.
func CopyDir(src string, dst string) (err error) {

	src = filepath.Clean(src)
	dst = filepath.Clean(dst)

	si, err := os.Stat(src)
	if err != nil {
		logging.Error(err).Send()
		return err
	}
	if !si.IsDir() {
		return fmt.Errorf("source is not a directory")
	}

	_, err = os.Stat(dst)
	if err != nil && !os.IsNotExist(err) {
		logging.Error(err).Send()
		return err
	}
	if err == nil {
		return fmt.Errorf("destination already exists")
	}

	err = os.MkdirAll(dst, si.Mode())
	if err != nil {
		logging.Error(err).Send()
		return err
	}

	entries, err := ioutil.ReadDir(src)
	if err != nil {
		logging.Error(err).Send()
		return err
	}

	for _, entry := range entries {
		srcPath := filepath.Join(src, entry.Name())
		dstPath := filepath.Join(dst, entry.Name())

		if entry.IsDir() {
			err = CopyDir(srcPath, dstPath)
			if err != nil {
				logging.Error(err).Send()
				return err
			}
		} else {
			// Skip symlinks.
			if entry.Mode()&os.ModeSymlink != 0 {
				continue
			}

			err = CopyFile(srcPath, dstPath)
			if err != nil {
				logging.Error(err).Send()
				return err
			}
		}
	}

	return err
}

func IsEmpty(path string) (bool, error) {
	if !FileExists(path) {
		return true, nil
	}
	isDir, err := FileIsDir(path)
	if err != nil {
		return false, err
	}
	if !isDir {
		return false, errors.New(fmt.Sprintf("File %s is not dir", path))
	}

	entries, err := ioutil.ReadDir(path)
	if err != nil {
		logging.Error(err).Send()
		return false, err
	}
	if len(entries) == 0 {
		return true, nil
	}
	return false, nil
}

func RemoveContents(dir string) error {
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	names, err := d.Readdirnames(-1)
	if err != nil {
		return err
	}
	for _, name := range names {
		err = os.RemoveAll(filepath.Join(dir, name))
		if err != nil {
			return err
		}
	}
	return nil
}
