package logs

import (
	"bufio"
	"github.com/apulisai/sdk/go-utils/logging"
	"github.com/gocarina/gocsv"
	"github.com/pkg/errors"
	"io"
	"io/ioutil"
	"os"
	"path"
)

// ReadAll reads index file while guarding against partial read by discarding content after the sentinel byte.
// In case the file does not exist, it will return emtpy []byte and report no error.
func ReadAll(path string) (content []byte, err error) {

	fin, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			err = nil
			return
		}
		err = errors.Wrapf(err, "path: %s", path)
		return
	}
	defer func() {
		warn := fin.Close()
		if warn != nil {
			logging.Warn().Msgf("Close error: %+v, path: %s, ignoring it", warn, path)
		}
	}()

	bytes, err := ioutil.ReadAll(fin)
	if err != nil {
		err = errors.Wrapf(err, "path: %s", path)
		return
	}

	var endedAt int
	for i := len(bytes) - 1; i >= 0; i-- {
		if bytes[i] == sentinel {
			endedAt = i
			break
		}
	}
	content = bytes[:endedAt]
	return
}

func PeekLineCnt(path string, offset int, bound int) (cnt int, err error) {

	fin, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			// TODO: set err to nil?
			return
		}
		err = errors.Wrapf(err, "path: %s", path)
		return
	}
	defer func() {
		warn := fin.Close()
		if warn != nil {
			logging.Warn().Msgf("Close error: %+v, path: %s, ignoring it", warn, path)
		}
	}()

	newOffset, err := fin.Seek(int64(offset), 0)
	if err != nil {
		err = errors.Wrapf(err, "path: %s", path)
		return
	}
	if newOffset != int64(offset) {
		err = errors.Wrapf(err, "newOffset(%d) != inputOffset(%d), path: %s", newOffset, offset, path)
		return
	}

	fd := bufio.NewReader(fin)
	for cnt = 0; bound < 0 || cnt < bound; cnt++ {
		_, err = fd.ReadString(sentinel)
		if err != nil && err != io.EOF {
			err = errors.Wrapf(err, "path: %s", path)
			return
		} else if err == io.EOF {
			err = nil
			return
		}
	}
	return
}

type FileLines struct {
	Filepath string
	Lines    []string
}

// ReadLines reads log file at @filePath at @offset, at which offset should exist line @startedNo, and tries to return
// @expectedCnt lines starting at @expectedNo at offset @startedAt.
func ReadLines(filePath string, offset int, startedNo int, expectedNo int, expectedCnt int) (
	startedAt *int, res []string, err error) {

	fin, err := os.Open(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			err = nil // log file might be removed by rotation
			return
		}
		err = errors.Wrapf(err, "filePath: %s", filePath)
		return
	}
	defer func() {
		warn := fin.Close()
		if warn != nil {
			logging.Warn().Msgf("Close error: %s, filename: %s", warn, fin.Name())
		}
	}()

	newOffset, err := fin.Seek(int64(offset), 0)
	if err != nil {
		err = errors.Wrapf(err, "filePath: %s", filePath)
		return
	}
	if newOffset != int64(offset) {
		err = errors.Wrapf(err, "newOffset(%d) != inputOffset(%d), filePath: %s", newOffset, offset, filePath)
		return
	}

	cntLineCnt := startedNo
	curOffset := newOffset
	fd := bufio.NewReader(fin)
	for {
		var log string
		log, err = fd.ReadString(sentinel)
		if err != nil && err != io.EOF {
			err = errors.Wrapf(err, "filePath: %s", filePath)
			return
		} else if err == io.EOF {
			err = nil
			break
		}

		if cntLineCnt >= expectedNo {
			if startedAt == nil {
				var curOffset = int(curOffset)
				startedAt = &curOffset
			}
			res = append(res, log)
			if len(res) >= expectedCnt {
				return
			}
		}
		curOffset += int64(len(log))
		cntLineCnt++
	}

	return
}

func ReadIndexFile(indexPath string) (offsets Offsets, err error) {

	content, err := ReadAll(indexPath)
	if err != nil {
		return
	}

	if len(content) == 0 {
		return // otherwise, gocsv.UnmarshalBytes will error
	}

	if err = gocsv.UnmarshalBytes(content, &offsets); err != nil {
		err = errors.Wrapf(err, "indexPath: %s", indexPath)
		return
	}

	return
}

func ListLogFileNames(indexPath string) (res []string, err error) {

	offsets, err := ReadIndexFile(indexPath)
	if err != nil {
		return
	}

	seen := make(map[string]struct{})
	for _, p := range offsets {
		if _, ok := seen[p.Filename]; ok {
			continue
		}
		seen[p.Filename] = struct{}{}
		res = append(res, p.Filename)
	}

	return
}

// ListFilePaths currently imposes a real read on the index file
func ListFilePaths(indexPath string) (res []string, err error) {
	names, err := ListLogFileNames(indexPath)
	if err != nil {
		return
	}

	d := path.Dir(indexPath)
	for _, name := range names {
		res = append(res, path.Join(d, name))
	}

	return
}
