// Copyright 2020 Apulis Technology Inc. All rights reserved.

package storage

import (
	"fmt"
	"github.com/apulis/sdk/go-utils/storage/file"
	"os"
)

var MethodBackendMap = map[string]Method{
	"FILE": file.MethodBackendFile{},
}

type Storage struct {
	Schema string
	Err error
	Handler Method
}

func New(schemaType string) (*Storage, error) {
	s := &Storage{
		Schema: "",
		Err: nil,
	}

	_, ok := MethodBackendMap[schemaType]
	if !ok {
		return nil, fmt.Errorf("unknow schema = [%s]", schemaType)
	}

	s.Handler = MethodBackendMap[schemaType]
	return s, nil
}

// interface for storage
type Method interface {
	/*
	 * @Desc  store file from local to destination;
	 *        destination may be local file or S3 on aws due to dst schema
	 * @Param localFilePath 本地文件路径
	 * @Param dst           存储目的地（本地文件、S3、etc.）, dst必须是带schema的格式
	 * @Param perm          目标文件的权限
	 */
	StoreFile(localFilePath string, dst string, perm os.FileMode) error
	/*
	 * @Desc  移动文件，从src移动到dst; src, dst必须是带schema格式
	 * @Param src 源文件
	 * @Param dst 目标文件
	 */
	MoveFile(src string, dst string) error
	/*
	 * @Desc  拷贝文件，从src拷贝到dst; src, dst必须是带schema格式
	 * @Param src 源文件
	 * @Param dst 目标文件
	 */
	CopyFile(src string, dst string) error
	/*
	 * @Desc  删除文件，dst必须是带schema格式
	 * @Param dst 目标文件
	 */
	DeleteFile(dst string) error
	/*
	 * @Desc  创建目录，dst是目录，必须是带schema格式
	 * @Param dst 需要创建的目录；对于S3来说，
	 */
	Mkdir(dst string) error
}
