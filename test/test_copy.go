// Copyright 2020 Apulis Technology Inc. All rights reserved.

package main

import (
	"flag"
	"fmt"
	"github.com/apulis/sdk/go-utils/storage"
	"github.com/apulis/sdk/go-utils/storage/comm"
)

// ./test_copy -src="FILE:///tmp/helloworld.txt" -dst="FILE:///data/helloworld.txt"
func main() {
	var srcPathSchema = flag.String("src", "", "source file local path")
	var dstPathSchema = flag.String("dst", "", "dst resource schema")
	flag.Parse()

	s, err := storage.New(comm.SCHEMA_TYPE_LOCALFILE)
	if err != nil {
		fmt.Printf("create storage failed, err = %v\n", err)
		return
	}

	err = s.Handler.CopyFile(*srcPathSchema, *dstPathSchema)
	if err != nil {
		fmt.Printf("CopyFile failed, err = %v\n", err)
		return
	}

	srcFile, _ := comm.GetSchemaFile(*srcPathSchema)
	dstFile, _ := comm.GetSchemaFile(*dstPathSchema)
	fmt.Printf("copy file succ, src = %s, dst = %s\n", srcFile, dstFile)
	return
}