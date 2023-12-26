// Package compress
// source: init-container
package compress

import (
	"archive/zip"
	"fmt"
	"github.com/apulisai/sdk/go-utils/logging"
	"io"
	"os"
	"path"
	"strings"
)

func Compress(src []string, dest string) error {
	buf := NewBuffer()
	return BufferCompress(src, dest, buf)
}

//压缩文件
//files 文件数组，可以是不同dir下的文件或者文件夹
//dest 压缩文件存放地址
func BufferCompress(srcs []string, dest string, buf []byte) error {
	logging.Info().Msgf("compressing file: %s, %s", srcs, dest)
	var files []*os.File
	//parentPath, srcFileName := GetSplitSlash().SplitKey(src)
	for idx, src := range srcs {
		file, err := os.Open(src)
		if err != nil {
			return err
		}
		files = append(files, file)
		defer func() {
			_ = files[idx].Close()
		}()
	}
	d, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer d.Close()
	w := zip.NewWriter(d)
	defer w.Close()
	for _, file := range files {
		err = compress(file, "", w, buf)
		if err != nil {
			return err
		}
	}
	return nil
}

func compress(file *os.File, prefix string, zw *zip.Writer, buf []byte) error {
	info, err := file.Stat()
	if err != nil {
		return err
	}
	if info.IsDir() {
		prefix = prefix + "/" + info.Name()
		fileInfos, err := file.Readdir(-1)
		if err != nil {
			return err
		}
		for _, fi := range fileInfos {
			f, err := os.Open(file.Name() + "/" + fi.Name())
			if err != nil {
				return err
			}
			err = compress(f, prefix, zw, buf)
			if err != nil {
				return err
			}
		}
	} else {
		header, err := zip.FileInfoHeader(info)
		header.Name = prefix + "/" + header.Name
		if err != nil {
			return err
		}
		writer, err := zw.CreateHeader(header)
		if err != nil {
			return err
		}
		_, err = io.CopyBuffer(writer, file, buf)
		file.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

//解压
func DeCompress(zipFile, dest string, buf []byte) error {
	fmt.Println("DeCompressing file", zipFile, dest)
	reader, err := zip.OpenReader(zipFile)
	if err != nil {
		return err
	}
	defer reader.Close()
	for _, file := range reader.File {
		fmt.Println("read file in zip", file.Name)
		filename := path.Join(dest, file.Name)
		if file.FileInfo().IsDir() {
			err = os.MkdirAll(filename, 0755)
			if err != nil {
				logging.Error(err).Send()
				return err
			}
			continue
		} else {
			if strings.Contains(file.Name, "/") {
				dir, _ := GetSplitSlash().SplitKey(filename)
				err = os.MkdirAll(dir, 0755)
				if err != nil {
					logging.Error(err).Send()
					return err
				}
			}
		}
		rc, err := file.Open()
		if err != nil {
			logging.Error(err).Send()
			return err
		}
		defer rc.Close()
		w, err := os.Create(filename)
		if err != nil {
			logging.Error(err).Send()
			return err
		}
		fmt.Println("DeCompressing file", filename)
		defer w.Close()
		_, err = io.CopyBuffer(w, rc, buf)
		if err != nil {
			logging.Error(err).Send()
			return err
		}
		w.Close()
		rc.Close()
	}
	return nil
}
