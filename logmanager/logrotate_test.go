package logmanager

import (
	"testing"
)

func TestUpdateIndexFileE(t *testing.T) {
	err := UpdateIndexE("index", "pod1", "abc", false, 125, 1)
	if err != nil {
		panic(err)
	}
}
