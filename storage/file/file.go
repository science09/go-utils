// Copyright 2020 Apulis Technology Inc. All rights reserved.

package file

import (
	"fmt"
	"github.com/apulis/sdk/go-utils/storage/comm"
	"io/ioutil"
	"os"
	"path/filepath"
)

type MethodBackendFile struct {
	Cfg comm.HandlerCfg
}

func (s *MethodBackendFile) IsValidSchema(resource string) bool {
	schema, err := comm.GetSchema(resource)
	if err != nil {
		return false
	}

	return schema == comm.SCHEMA_TYPE_LOCALFILE
}

func (s *MethodBackendFile) IsFileExist(localFile string) bool {
	_, err := os.Stat(localFile)
	if err == nil {
		return true
	}

	return false
}

func (s *MethodBackendFile) IsRegularFile(localFile string) bool {
	return !s.IsDir(localFile)
}

func (s *MethodBackendFile) IsDir(localFile string) bool {
	info, err := os.Stat(localFile)
	if err != nil {
		return false
	}
	return info.IsDir()
}

func (s *MethodBackendFile) AutoMkdir(dst string) error {
	dstFilePath, err := comm.GetSchemaFile(dst)
	if err != nil {
		return err
	}

	dir := filepath.Dir(dstFilePath)
	err = os.MkdirAll(dir, 0755)
	if err != nil {
		return err
	}
	return nil
}

func (s *MethodBackendFile) Init(cfg comm.HandlerCfg) error {
	s.Cfg = cfg
	return nil
}

func (s *MethodBackendFile) StoreFile(localFilePath string, dst string, perm os.FileMode) error {
	if !s.IsValidSchema(dst) {
		return comm.ErrTypeInvalidSchema
	}

	dstFile, err := comm.GetSchemaFile(dst)
	if err != nil {
		return err
	}

	if s.IsFileExist(dstFile) {
		return comm.ErrTypeDstFileExist
	}

	err = s.AutoMkdir(dst)
	if err != nil {
		return err
	}

	input, err := ioutil.ReadFile(localFilePath)
	if err != nil {
		return fmt.Errorf("%v", err)
	}

	err = ioutil.WriteFile(dstFile, input, perm)
	if err != nil {
		return fmt.Errorf("%v", err)
	}

	return nil
}

func (s *MethodBackendFile) GetFile(src string, dstLocalPath string, perm os.FileMode) error {
	if !s.IsValidSchema(src) {
		return comm.ErrTypeInvalidSchema
	}

	srcFile, err := comm.GetSchemaFile(src)
	if err != nil {
		return err
	}

	// 判断目标文件，避免被覆盖
	if s.IsFileExist(dstLocalPath) {
		return comm.ErrTypeDstFileExist
	}

	input, err := ioutil.ReadFile(srcFile)
	if err != nil {
		return fmt.Errorf("%v", err)
	}

	err = ioutil.WriteFile(dstLocalPath, input, perm)
	if err != nil {
		return fmt.Errorf("%v", err)
	}

	return nil
}

func (s *MethodBackendFile) CopyFile(src string, dst string) error {
	if !s.IsValidSchema(src) {
		return comm.ErrTypeInvalidSchema
	}

	if !s.IsValidSchema(dst) {
		return comm.ErrTypeInvalidSchema
	}

	srcFile, err := comm.GetSchemaFile(src)
	if err != nil {
		return err
	}

	dstFile, err := comm.GetSchemaFile(dst)
	if err != nil {
		return err
	}

	if s.IsFileExist(dstFile) {
		return comm.ErrTypeDstFileExist
	}

	info, err := os.Stat(srcFile)
	if err != nil {
		return err
	}

	input, err := ioutil.ReadFile(srcFile)
	if err != nil {
		return fmt.Errorf("%v", err)
	}

	// perm按srcFile原样复制
	err = ioutil.WriteFile(dstFile, input, info.Mode())
	if err != nil {
		return fmt.Errorf("%v", err)
	}

	return nil
}

func (s *MethodBackendFile) MoveFile(src string, dst string) error {
	if !s.IsValidSchema(src) {
		return comm.ErrTypeInvalidSchema
	}

	if !s.IsValidSchema(dst) {
		return comm.ErrTypeInvalidSchema
	}

	srcFile, err := comm.GetSchemaFile(src)
	if err != nil {
		return err
	}

	dstFile, err := comm.GetSchemaFile(dst)
	if err != nil {
		return err
	}

	if s.IsFileExist(dstFile) {
		return comm.ErrTypeDstFileExist
	}

	err = os.Rename(srcFile, dstFile)
	if err != nil {
		return err
	}

	return err
}

func (s *MethodBackendFile) DeleteFile(dst string) error {
	if !s.IsValidSchema(dst) {
		return comm.ErrTypeInvalidSchema
	}

	dstFile, err := comm.GetSchemaFile(dst)
	if err != nil {
		return err
	}

	if s.IsDir(dstFile) {
		return comm.ErrTypeIsDir
	}

	err = os.Remove(dstFile)
	if err != nil {
		return err
	}

	return nil
}

func (s *MethodBackendFile) Mkdir(dst string) error {
	dstDirPath, err := comm.GetSchemaFile(dst)
	if err != nil {
		return err
	}

	err = os.MkdirAll(dstDirPath, 0755)
	if err != nil {
		return err
	}
	return nil
}
