package compress

const defaultBufferSize int64 = 5 * 8 * 1024 * 1024 // 5*8M

func NewBuffer() []byte {
	buf := make([]byte, defaultBufferSize)
	return buf
}
