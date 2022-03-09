package main

import (
	"fmt"
	"github.com/apulisai/sdk/go-utils/storage/comm"
)

func main() {
	contents, err := comm.FilePathWalkDir("/Users/luolingxiao/Desktop/empty_dir")
	if err != nil {
		panic(err)
	}
	for _, content := range contents {
		fmt.Println(content)
	}
}
