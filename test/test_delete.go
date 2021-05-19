// Copyright 2020 Apulis Technology Inc. All rights reserved.

package main

import (
	"flag"
	"fmt"
	"github.com/apulis/sdk/go-utils/storage"
	"github.com/apulis/sdk/go-utils/storage/comm"
)

// ./test_delete -dst="FILE:///data/helloworld.txt"
func main() {
	var dstPathSchema = flag.String("dst", "", "dst resource schema")
	flag.Parse()

	s, err := storage.New(comm.SCHEMA_TYPE_LOCALFILE)
	if err != nil {
		fmt.Printf("create storage failed, err = %v\n", err)
		return
	}

	err = s.Handler.DeleteFile(*dstPathSchema)
	if err != nil {
		fmt.Printf("DeleteFile failed, err = %v\n", err)
		return
	}

	dstFile, err := comm.GetSchemaFile(*dstPathSchema)
	fmt.Printf("delete local file succ, dst file = %s\n", dstFile)
	return
}