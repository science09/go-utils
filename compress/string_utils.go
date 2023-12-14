package compress

import (
	"fmt"
	"strings"
)

const (
	SPLIT_POINT = "."
	SPLIT_STRIK = "-"
	SPLIT_SLASH = "/"
)

type Split interface {
	BuildKey(key string, key1 string) string
	SplitKey(key string) (string, string)
}

type SplitStrik struct {
}

func (svc SplitStrik) BuildKey(key string, key1 string) string {
	return fmt.Sprintf("%s%s%s", key, SPLIT_STRIK, key1)
}
func (svc SplitStrik) SplitKey(key string) (string, string) {
	idx := strings.LastIndex(key, SPLIT_STRIK)
	key1 := key[:idx]
	key2 := key[idx+1:]
	return key1, key2
}

type SplitPoint struct {
}

func (svc SplitPoint) BuildKey(key string, key1 string) string {
	return fmt.Sprintf("%s%s%s", key, SPLIT_POINT, key1)
}
func (svc SplitPoint) SplitKey(key string) (string, string) {
	idx := strings.LastIndex(key, SPLIT_POINT)
	key1 := key[:idx]
	key2 := key[idx+1:]
	return key1, key2
}

type SplitSlash struct {
}

func (svc SplitSlash) BuildKey(key string, key1 string) string {
	return fmt.Sprintf("%s%s%s", key, SPLIT_SLASH, key1)
}
func (svc SplitSlash) SplitKey(key string) (string, string) {
	idx := strings.LastIndex(key, SPLIT_SLASH)
	key1 := key[:idx]
	key2 := key[idx+1:]
	return key1, key2
}

var SplitorPoint = SplitPoint{}
var SplitorStrik = SplitStrik{}
var SplitorSlash = SplitSlash{}

func GetSplitor(split string) Split {
	switch split {
	case SPLIT_POINT:
		return SplitorPoint
	case SPLIT_STRIK:
		return SplitorStrik
	case SPLIT_SLASH:
		return SplitorSlash
	}
	return SplitorStrik
}
func GetSplitPoint() Split {
	return SplitorPoint
}
func GetSplitStrik() Split {
	return SplitorStrik
}
func GetSplitSlash() Split {
	return SplitorSlash
}
