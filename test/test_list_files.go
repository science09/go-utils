package main

import (
	"flag"
	"fmt"
	"github.com/apulisai/sdk/go-utils/storage"
	"github.com/apulisai/sdk/go-utils/storage/comm"
)

// ./test_list_file -dirpath=???
func main() {
	var dirPath = flag.String("dirpath", "", "directory path")
	flag.Parse()

	s, err := storage.New("FILE")
	if err != nil {
		fmt.Printf("create storage failed, err = %v\n", err)
		return
	}

	err = s.Handler.Init(comm.HandlerCfg{
		Debug: false,
	})
	if err != nil {
		fmt.Printf("init failed, err = %v\n", err)
		return
	}
	contents, err := s.Handler.ListDirFilesAll("FILE:/"+*dirPath)
	if err != nil {
		panic(err)
	}
	for _, content := range contents {
		fmt.Println(content)
	}
}

