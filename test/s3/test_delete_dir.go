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
	"flag"
	"fmt"
	"github.com/apulisai/sdk/go-utils/storage"
	"github.com/apulisai/sdk/go-utils/storage/comm"
)

// PASS
// ./test_delete_dir \
//  -accesskey=???????????? \
//  -secretkey=???????????? \
// 	-endpoint=http://host:port
func main() {
	var accessKey = flag.String("accesskey", "", "access key")
	var secretKey = flag.String("secretkey", "", "secret key")
	var endpoint = flag.String("endpoint", "", "endpoint")
	flag.Parse()

	s, err := storage.New("S3")
	if err != nil {
		fmt.Printf("create storage failed, err = %v\n", err)
		return
	}

	err = s.Handler.Init(comm.HandlerCfg{
		Debug: false,
		S3Conf: comm.S3Conf{
			AccessKey: *accessKey,
			SecretKey: *secretKey,
			Endpoint:  *endpoint,
		},
	})
	if err != nil {
		fmt.Printf("init failed, err = %v\n", err)
		return
	}
	// TODO if you want to delete everything under SOMEBUCKET; you must passin S3://SOMEBUCKET/
	err = s.Handler.DeleteDir("S3://test-bucket-1/someonelikeyou-desktop", true)
	if err != nil {
		panic(err)
	}

}


