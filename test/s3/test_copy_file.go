package main

import (
	"flag"
	"fmt"
	"github.com/apulisai/sdk/go-utils/storage"
	"github.com/apulisai/sdk/go-utils/storage/comm"
)

// PASS
// ./test_copy_file \
//  -accesskey=qS3L80UF3FdgcBZa3n6SnmI2 \
//  -secretkey=FeGZhXqNnzHb7K93myVRLd9ede9qTqrGG40Me9DdBu0vdb2P \
// 	-endpoint=http://192.168.1.37:9009 \
//  -srcfile=test-bucket-2/b/1.md
//  -dstfile=test-bucket-2/b/2.md
func main() {
	var accessKey = flag.String("accesskey", "", "access key")
	var secretKey = flag.String("secretkey", "", "secret key")
	var endpoint = flag.String("endpoint", "", "endpoint")
	var srcFile = flag.String("srcfile", "", "source file")
	var dstFile = flag.String("dstfile", "", "destination file")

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
	err = s.Handler.CopyFile("S3://"+*srcFile, "S3://"+*dstFile)
	if err != nil {
		panic(err)
	}

}

