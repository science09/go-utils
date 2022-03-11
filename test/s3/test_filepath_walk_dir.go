///////////////////////////////////////////////////////////////////////////////
//
// Copyright (c) 2019-present ApulisAI Technology (Shenzhen) Incorporated. All Rights Reserved
//
//
// Distributed under the MIT License (http://opensource.org/licenses/MIT)
//
///////////////////////////////////////////////////////////////////////////////
package main

import (
	"fmt"
	"github.com/apulisai/sdk/go-utils/storage/comm"
)

func main() {
	contents, err := comm.FilePathWalkDir("/Users/someonelikeyou/Desktop/empty_dir", false)
	if err != nil {
		panic(err)
	}
	for _, content := range contents {
		fmt.Println(content)
	}
}
