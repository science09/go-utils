/*

1. index 文件
- 要有首条记录, 不然不知道文件名
- 要有 fin 信号

note:
1. When opening a file, keep in mind that the file might have already been deleted by log rotation.
*/

package logs

import (
	"github.com/apulisai/sdk/go-utils/logging"
	"github.com/gocarina/gocsv"
	"github.com/pkg/errors"
	"path"
	"time"
)

const (
	READ_AHEAD_LINE_CNT = 1000

	sentinel byte = '\n'
)

type Offset struct {
	Filename string `csv:"filename"`
	LineNo   int    `csv:"lineNo"`
	Offset   int    `csv:"offset"`
}

type Offsets []*Offset

type Manager struct {
	WorkDir       string
	IndexFilename string

	cache Cacher
	cm    Offsets

	cachePrefix   string
	cacheDuration time.Duration
}

func NewReader(workDir string, indexFilename string, cacher Cacher) (m *Manager, err error) {
	m = &Manager{
		WorkDir:       path.Clean(workDir),
		IndexFilename: indexFilename,

		cache:         cacher,
		cachePrefix:   "logrotate",
		cacheDuration: time.Hour,
	}
	err = m.init()
	return
}

func (self *Manager) getIndexFilepath() string {
	return path.Join(self.WorkDir, self.IndexFilename)
}

func (self *Manager) init() (err error) {

	if self.cache != nil {
		key := self.getCacheKey()
		iCached, ok := self.cache.Get(key)
		if ok {
			cached, ok := iCached.(Offsets)
			if ok {
				self.cm = cached
				return
			} else {
				logging.Warn().Msgf("Cannot convert interface{} into Offsets")
			}
		}
	}

	content, err := ReadAll(path.Join(self.WorkDir, self.IndexFilename))
	if err != nil {
		return
	}

	var offsets Offsets
	if err = gocsv.UnmarshalBytes(content, &offsets); err != nil {
		err = errors.Wrapf(err, "IndexFilename: %s", self.IndexFilename)
		return
	}

	//logging.Debug().Interface("offsets", offsets).Send()
	if self.cache != nil {
		key := self.getCacheKey()
		self.setCache(offsets)
	}

	self.cm = offsets
	return
}

// ListFilePaths currently imposes a real read on the index file
func (self *Manager) ListFilePaths() (res []string, err error) {
	names, err := ListLogFileNames(self.getIndexFilepath())
	if err != nil {
		return
	}

	for _, name := range names {
		res = append(res, path.Join(self.WorkDir, name))
	}

	return
}

// GetLogs reads log file(s) of @fileName for @lineCnt lines starting at @lineNo
// note: lineCnt 较大时的跨文件处理
func (self *Manager) GetLogs(lineNo int, lineCnt int) (res []string, err error) {

	o := self.firstOffset(lineNo)
	if o == nil {
		logging.Warn().Msgf("cannot find 1st offset for index: %s, lineNo: %d, lineCnt: %d", self.IndexFilename, lineNo, lineCnt)
		return
	}

	res, err = ReadLines(path.Join(self.WorkDir, o.Filename), o.Offset, o.LineNo, lineNo, lineCnt)
	if err != nil {
		return
	}

	self.tryUpdateCache(res, lineNo)

	for len(res) < lineCnt { // if lines in @res is not enough

		lineNo += len(res)
		lineCnt -= len(res)

		o := self.nextFileOffset(o) // TODO: 可能修正思路?
		if o == nil {
			break
		}

		var curRes []string
		curRes, err = ReadLines(path.Join(self.WorkDir, o.Filename), o.Offset, o.LineNo, lineNo, lineCnt)
		if err != nil {
			return
		}

		self.tryUpdateCache(curRes, lineNo)

		res = append(res, curRes...)
	}

	return
}

// GuessTotalCnt tries to get the total line count. It could not guarantee a precise count due to the decoupled
// log-writing nature.
func (self *Manager) GuessTotalCnt() (int, error) {

	o := self.lastOffset()
	if o == nil {
		logging.Warn().Msgf("cannot find any offset for index: %s", self.IndexFilename)
		return 0, nil
	}

	peek, err := PeekLineCnt(path.Join(self.WorkDir, o.Filename), o.Offset, READ_AHEAD_LINE_CNT)
	if err != nil {
		return 0, err
	}

	return o.LineNo + peek, nil
}

func (self *Manager) setCache(offsets Offsets) {
	self.cache.Set(key, offsets, self.cacheDuration)

}
