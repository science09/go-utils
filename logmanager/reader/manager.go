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

type Manager struct {
	WorkDir       string
	IndexFilename string

	cm Offsets
}

func NewReader(workDir string, indexFilename string, cm Offsets) (m *Manager) {
	m = &Manager{
		WorkDir:       path.Clean(workDir),
		IndexFilename: indexFilename,
		cm:            cm,
	}
	return
}

func (self *Manager) getIndexFilepath() string {
	return path.Join(self.WorkDir, self.IndexFilename)
}

// GetLogs reads log file(s) of @fileName for @lineCnt lines starting at @lineNo
// note: lineCnt 较大时的跨文件处理
func (self *Manager) GetLogs(lineNo int, lineCnt int) (startedOffset *int, res []FileLines, err error) {

	o := self.firstOffset(lineNo)
	if o == nil {
		logging.Warn().Msgf("cannot find 1st offset for index: %s, lineNo: %d, lineCnt: %d", self.IndexFilename, lineNo, lineCnt)
		return
	}

	var curLineCnt int

	firstFilePath := path.Join(self.WorkDir, o.Filename)
	startedOffset, lines, err := ReadLines(firstFilePath, o.Offset, o.LineNo, lineNo, lineCnt)
	if err != nil {
		return
	}
	if len(lines) > 0 {
		curLineCnt += len(lines)
		res = append(res, FileLines{
			Filepath: firstFilePath,
			Lines:    lines,
		})
	}

	for curLineCnt < lineCnt { // if lines in @res is not enough

		lineNo += len(res)
		lineCnt -= len(res)

		o := self.nextFileOffset(o) // TODO: 可能修正思路?
		if o == nil {
			break
		}

		var curRes []string
		var curResOffset *int
		var curFilepath = path.Join(self.WorkDir, o.Filename)
		curResOffset, curRes, err = ReadLines(curFilepath, o.Offset, o.LineNo, lineNo, lineCnt)
		if err != nil {
			return
		}
		if startedOffset == nil {
			startedOffset = curResOffset
		}

		// ending loop
		if len(curRes) > 0 {
			curLineCnt += len(curRes)
			res = append(res, FileLines{
				Filepath: curFilepath,
				Lines:    curRes,
			})
		}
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
