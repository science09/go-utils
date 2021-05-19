// Copyright 2020 Apulis Technology Inc. All rights reserved.

package main

import (
	"flag"
	"fmt"
	"github.com/apulis/sdk/go-utils/storage"
	"github.com/apulis/sdk/go-utils/storage/comm"
)

// ./test_store -src="/tmp/helloworld.txt" -dst="FILE:///data/helloworld.txt"
func main() {
	var srcPath = flag.String("src", "", "source file local path")
	var dstPathSchema = flag.String("dst", "", "dst resource schema")
	flag.Parse()

	s, err := storage.New(comm.SCHEMA_TYPE_LOCALFILE)
	if err != nil {
		fmt.Printf("create storage failed, err = %v\n", err)
		return
	}

	err = s.Handler.StoreFile(*srcPath, *dstPathSchema, 0644)
	if err != nil {
		fmt.Printf("StoreFile failed, err = %v\n", err)
		return
	}

	dstFile, err := comm.GetSchemaFile(*dstPathSchema)
	fmt.Printf("storage local file succ, dst file = %s\n", dstFile)
	return
}