package main

import (
	"fmt"
	"github.com/apulisai/sdk/go-utils/storage"
	"github.com/apulisai/sdk/go-utils/storage/comm"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
)

func main() {
	s, err := storage.New("S3")
	if err != nil {
		fmt.Printf("create storage failed, err = %v\n", err)
		return
	}
	err = s.Handler.Init(comm.HandlerCfg{
		Debug: false,
		S3Conf: comm.S3Conf{
			AccessKey: "xl12345678",
			SecretKey: "xl12345678",
			Endpoint:  "http://192.168.1.185:9000",
		},
	})
	if err != nil {
		fmt.Printf("init storage failed, err = %v\n", err)
		return
	}
	items, err := s.Handler.ListDirItems("S3://bk1/images")
	fmt.Println(items)

	var srcPathWithSchema = "S3://bk1/images/1.jpg"
	info, err := s.Handler.GetFileInfo(srcPathWithSchema)
	fmt.Println(info.Name)
	f, err := s.Handler.OpenFile(srcPathWithSchema)
	if err != nil {
		fmt.Printf("OpenFile failed, err = %v\n", err)
		return
	}
	config, _, err := image.DecodeConfig(f)
	if err != nil {
		fmt.Printf("image  DecodeConfig failed, err = %v\n", err)
		return
	}
	fmt.Println(config.Height, config.Width)

	//defer f.Close()
}
