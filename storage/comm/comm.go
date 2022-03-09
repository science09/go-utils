///////////////////////////////////////////////////////////////////////////////
//
// Copyright (c) 2019-present ApulisAI Technology (Shenzhen) Incorporated. All Rights Reserved
//
//
// Distributed under the MIT License (http://opensource.org/licenses/MIT)
//
///////////////////////////////////////////////////////////////////////////////

package comm

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type HandlerCfg struct {
	Debug bool
	S3Conf S3Conf
}

type S3Conf struct {
	AccessKey string
	SecretKey string
	Endpoint  string
}

const (
	SCHEMA_TYPE_LOCALFILE = "FILE"
	SCHEMA_TYPE_S3        = "S3"
)

const (
	REMOTE_RESOURCE_SCHEMA_IDENTITY = "://"
	SLASH                           = "/"
)

var (
	ErrTypeInvalidSchema  = errors.New("invalid storage schema")
	ErrTypeInvalidDir     = errors.New("invalid storage dir")
	ErrTypeInvalidParam   = errors.New("invalid param")
	ErrTypeDstFileExist   = errors.New("dst file exist")
	ErrTypeIsDir          = errors.New("is directory")
	ErrTypeNotImplemented = errors.New("method is not implemented")
	ErrGetS3Bucket        = errors.New("get s3 bucket failed")
)

func IsRemoteResource(resource string) bool {
	return strings.Contains(resource, REMOTE_RESOURCE_SCHEMA_IDENTITY)
}

func GetSchema(resource string) (string, error) {
	parts := strings.Split(resource, REMOTE_RESOURCE_SCHEMA_IDENTITY)
	if len(parts) != 2 {
		return "", fmt.Errorf("invalid resource path = [%s]", resource)
	}
	return parts[0], nil
}

func GetSchemaFile(resource string) (string, error) {
	parts := strings.Split(resource, "://")
	if len(parts) != 2 {
		return "", fmt.Errorf("invalid resource path = [%s]", resource)
	}
	return parts[1], nil
}

func IsDir(localFile string) bool {
	info, err := os.Stat(localFile)
	if err != nil {
		return false
	}
	return info.IsDir()
}

func FilePathWalkDir(root string) ([]string, error) {
	var files []string
	if !IsDir(root) {
		return nil, errors.New(fmt.Sprintf("%s is not a directory", root))
	}
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		// TODO now I am ignoring symbolic links
		// TODO should I return error if there is a single symbolic link in this directory
		if !info.IsDir() && info.Mode() & os.ModeSymlink == 0{
			files = append(files, path)
		}
		return nil
	})
	return files, err
}
