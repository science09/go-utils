// Copyright 2020 Apulis Technology Inc. All rights reserved.

package main

import (
	"fmt"
	"github.com/apulis/sdk/go-utils/storage"
	"github.com/apulis/sdk/go-utils/storage/comm"
)

func main() {
	src := "FILE:///tmp/helloworld.txt"
	dst := "FILE:///data/helloworld.txt"

	s, err := storage.New(comm.SCHEMA_TYPE_LOCALFILE)
	if err != nil {
		fmt.Printf("create storage failed, err = %v\n", err)
		return
	}

	err = s.Handler.MoveFile(src, dst)
	if err != nil {
		fmt.Printf("MoveFile failed, err = %v\n", err)
		return
	}

	fmt.Printf("move local file succ\n")
	return
}