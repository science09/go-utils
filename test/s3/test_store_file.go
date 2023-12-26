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
// ./test_store_file -accesskey=???????????? -secretkey=???????????? -endpoint=http://host:port
func main() {
	//var accessKey = flag.String("accesskey", "", "access key")
	//var secretKey = flag.String("secretkey", "", "secret key")
	//var endpoint = flag.String("endpoint", "", "endpoint")
	var accessKey = "YUI7DMOTJX9W0XWSITIG"
	var secretKey = "hpWaOsRb14AfzO8bYQX1VAhkmnPKsM4hiY0SgQEH"
	var endpoint = "obs.cn-south-1.myhuaweicloud.com"
	flag.Parse()

	s, err := storage.New("S3")
	if err != nil {
		fmt.Printf("create storage failed, err = %v\n", err)
		return
	}

	err = s.Handler.Init(comm.HandlerCfg{
		Debug: false,
		S3Conf: comm.S3Conf{
			AccessKey: accessKey,
			SecretKey: secretKey,
			Endpoint:  endpoint,
		},
	})
	if err != nil {
		fmt.Printf("init failed, err = %v\n", err)
		return
	}
	err = s.Handler.StoreFile("/mnt/d/aaaa.zip", "S3://kong-test/test/aaaa1.zip", 0644)
	//err = s.Handler.StoreFile("/mnt/d/test.tar", "S3://kong-test/test/test.tar", 0644)
	if err != nil {
		panic(err)
	}

}
