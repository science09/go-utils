package writer

import (
	"testing"
)

func TestUpdateIndexFileE(t *testing.T) {
	err := UpdateIndexE("index", "abc", false, 125, 1)
	if err != nil {
		panic(err)
	}
}
