package main

import (
	"flag"
	"fmt"
	"github.com/apulisai/sdk/go-utils/storage"
	"github.com/apulisai/sdk/go-utils/storage/comm"
)

// PASS
// ./test_copy_from_remote_dir \
//  -accesskey=qS3L80UF3FdgcBZa3n6SnmI2 \
//  -secretkey=FeGZhXqNnzHb7K93myVRLd9ede9qTqrGG40Me9DdBu0vdb2P \
// 	-endpoint=http://192.168.1.37:9009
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
	// TODO how to deal with soft link
	err = s.Handler.CopyFromRemoteDir("S3://test-bucket-1/corrado-empty-dir", "/Users/luolingxiao/Desktop/downloadfroms3/")
	if err != nil {
		panic(err)
	}
}



