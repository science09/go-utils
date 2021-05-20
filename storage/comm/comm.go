// Copyright 2020 Apulis Technology Inc. All rights reserved.

package comm

import (
	"errors"
	"fmt"
	"strings"
)

type HandlerCfg struct {
	Debug bool
}

const (
	SCHEMA_TYPE_LOCALFILE = "FILE"
	SCHEMA_TYPE_S3        = "S3"
)

var (
	ErrTypeInvalidSchema  = errors.New("invalid storage schema")
	ErrTypeDstFileExist   = errors.New("dst file exist")
	ErrTypeIsDir          = errors.New("is directory")
	ErrTypeNotImplemented = errors.New("method is not implemented")
	ErrGetS3Bucket        = errors.New("get s3 bucket failed")
)

func GetSchema(resource string) (string, error) {
	parts := strings.Split(resource, "://")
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
