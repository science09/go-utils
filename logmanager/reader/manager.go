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
	PodName  string `csv:"podName"`
	Filename string `csv:"filename"`
	LineNo   int    `csv:"lineNo"`
	Offset   int    `csv:"offset"`
}

type Offsets []*Offset

type offsetMap map[string]Offsets

type Manager struct {
	WorkDir       string
	IndexFilename string

	// key 为 podName, value 为该 pod 的日志文件的 offsets
	m offsetMap
}

func NewManager(workDir string, indexFilename string) (m *Manager, err error) {
	m = &Manager{
		WorkDir:       path.Clean(workDir),
		IndexFilename: indexFilename,
		m:             nil,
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
	m := make(offsetMap)
	for _, o := range offsets {
		o := *o
		m[o.PodName] = append(m[o.PodName], &o) // 写入的内容已有顺序了
	}

	self.m = m
	return
}

func (self *Manager) firstOffset(podName string, lineNo int) (firstOffset *Offset) {
	// note: 暂时没有优化性能的必要
	for _, o := range self.m[podName] {
		if o.LineNo <= lineNo {
			firstOffset = o
		} else {
			break
		}
	}
	return
}

func (self *Manager) lastOffset(podName string) *Offset {
	ofs := self.m[podName]
	if length := len(ofs); length > 0 {
		return ofs[length-1]
	}
	return nil
}

func (self *Manager) ListPodNames() (res []string) {
	for p := range self.m {
		res = append(res, p)
	}
	return
}

// GetLogs reads log file(s) of @podname for @lineCnt lines starting at @lineNo
// note: lineCnt 较大时的跨文件处理
func (self *Manager) GetLogs(podName string, lineNo int, lineCnt int) (res []string, err error) {

	o := self.firstOffset(podName, lineNo)
	if o == nil {
		logging.Warn().Msgf("cannot find 1st offset for podName: %s, lineNo: %d, lineCnt: %d", podName, lineNo, lineCnt)
		return
	}

	res, err = ReadLines(path.Join(self.WorkDir, o.Filename), o.Offset, o.LineNo, lineNo, lineCnt)
	if err != nil {
		return
	}

	for len(res) < lineCnt { // if lines in @res is not enough

		lineNo += len(res)
		lineCnt -= len(res)

		o := self.nextFileOffset(o)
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
func (self *Manager) GuessTotalCnt(podName string) (int, error) {

	o := self.lastOffset(podName)
	if o == nil {
		logging.Warn().Msgf("cannot find any offset for podName: %s", podName)
		return 0, nil
	}

	peek, err := PeekLineCnt(path.Join(self.WorkDir, o.Filename), o.Offset, READ_AHEAD_LINE_CNT)
	if err != nil {
		return 0, err
	}

	return o.LineNo + peek, nil
}

// nextFileOffset finds the next offset in the same file
func (self *Manager) nextFileOffset(cur *Offset) *Offset {
	if cur == nil {
		return nil
	}
	offsets := self.m[cur.PodName]

	var curIdx int
	for idx, o := range offsets {
		if o == cur {
			curIdx = idx
			break
		}
	}
	for idx := curIdx + 1; idx < len(offsets); idx++ {
		if offsets[idx].PodName == cur.PodName && offsets[idx].Filename != cur.Filename {
			return offsets[idx]
		}
	}
	return nil
}

func (self *Manager) ListLogFilePaths(podName string) (res []string) {
	seen := make(map[string]struct{})
	for _, o := range self.m[podName] {
		if _, ok := seen[o.Filename]; ok {
			continue
		}
		seen[o.Filename] = struct{}{}
		res = append(res, path.Join(self.WorkDir, o.Filename))
	}
	return
}
