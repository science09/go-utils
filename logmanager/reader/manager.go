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

type offsetMap map[string]Offsets

type Manager struct {
	WorkDir       string
	IndexFilename string

	cache Cacher
	m     Offsets
}

func NewReader(workDir string, indexFilename string, cacher Cacher) (m *Manager, err error) {
	m = &Manager{
		WorkDir:       path.Clean(workDir),
		IndexFilename: indexFilename,
		m:             nil,
		cache:         cacher,
	}
	err = m.init()
	return
}

func (self *Manager) init() (err error) {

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
	self.m = offsets
	return
}

func (self *Manager) firstOffset(lineNo int) (firstOffset *Offset) {
	// note: 暂时没有优化性能的必要
	for _, o := range self.m {
		if o.LineNo <= lineNo {
			firstOffset = o
		} else {
			break
		}
	}
	return
}

func (self *Manager) lastOffset() *Offset {
	ofs := self.m
	if length := len(ofs); length > 0 {
		return ofs[length-1]
	}
	return nil
}

func (self *Manager) ListFileNames() (res []string) {
	seen := make(map[string]struct{})
	for _, p := range self.m {
		if _, ok := seen[p.Filename]; ok {
			continue
		}
		seen[p.Filename] = struct{}{}
		res = append(res, p.Filename)
	}
	return
}

func (self *Manager) ListFilePaths() (res []string) {
	names := self.ListFileNames()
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

// nextFileOffset finds the next offset in a different file
func (self *Manager) nextFileOffset(cur *Offset) *Offset {
	if cur == nil {
		return nil
	}

	var curIdx int
	for idx, o := range self.m { // TODO: 可能改进效率
		if o == cur {
			curIdx = idx
			break
		}
	}
	for idx := curIdx + 1; idx < len(self.m); idx++ {
		if self.m[idx].Filename != cur.Filename {
			return self.m[idx]
		}
	}
	return nil
}
