// Copyright 2020 Apulis Technology Inc. All rights reserved.

package main

import (
	"fmt"
	"github.com/apulis/sdk/go-utils/storage"
	"github.com/apulis/sdk/go-utils/storage/comm"
)

func main() {
	dst := "FILE:///data/helloworld.txt"

	s, err := storage.New(comm.SCHEMA_TYPE_LOCALFILE)
	if err != nil {
		fmt.Printf("create storage failed, err = %v\n", err)
		return
	}

	err = s.Handler.StoreFile("/tmp/helloworld.txt", dst, 0644)
	if err != nil {
		fmt.Printf("StoreFile failed, err = %v\n", err)
		return
	}

	dstFile, err := comm.GetSchemaFile(dst)
	fmt.Printf("storage local file succ, dst file = %s\n", dstFile)
	return
}