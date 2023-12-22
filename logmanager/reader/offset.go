package logs

func (self *Manager) firstOffset(lineNo int) (firstOffset *Offset) {
	// note: 可优化为二分查找
	for _, o := range self.cm {
		if o.LineNo <= lineNo {
			firstOffset = o
		} else {
			break
		}
	}
	return
}

func (self *Manager) lastOffset() *Offset {
	ofs := self.cm
	if length := len(ofs); length > 0 {
		return ofs[length-1]
	}
	return nil
}

// nextFileOffset finds the next offset in a different file
func (self *Manager) nextFileOffset(cur *Offset) *Offset {
	if cur == nil {
		return nil
	}

	var curIdx int
	for idx, o := range self.cm { // TODO: 可能改进效率
		if o == cur {
			curIdx = idx
			break
		}
	}
	for idx := curIdx + 1; idx < len(self.cm); idx++ {
		if self.cm[idx].Filename != cur.Filename {
			return self.cm[idx]
		}
	}
	return nil
}
