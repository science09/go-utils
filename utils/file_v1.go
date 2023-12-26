package utils

import (
	"errors"
	"github.com/dustin/go-humanize"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type ResourceFile struct {
	Items     []*ResourceFile `json:"items"`
	RootPath  string          `json:"-"`
	FullPath  string          `json:"fullPath"`
	Path      string          `json:"path"`
	Name      string          `json:"name"`
	Size      int64           `json:"size"`
	HumanSize string          `json:"humanSize"` //人类友好的单位
	Extension string          `json:"extension"`
	ModTime   time.Time       `json:"modified"`
	Mode      os.FileMode     `json:"mode"`
	IsDir     bool            `json:"isDir"`
	IsSymlink bool            `json:"isSymlink"`
}

type FileReader struct {
	Content string        `json:"content"`
	File    *ResourceFile `json:"file"`
}

func NewRfReader(rootPath, subPath string) *FileReader {
	return &FileReader{
		File: NewRf(rootPath, subPath),
	}
}
func (f *FileReader) Read() error {
	path := filepath.Join(f.File.RootPath, f.File.Path)
	fi, err := os.Stat(path)
	if err != nil {
		if strings.Contains(err.Error(), "no such file or directory") {
			return nil
		}
		return err
	}
	if fi.IsDir() {
		return errors.New("this is dir , can not read")
	}
	_ = f.File.Fill()
	bytes, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	f.Content = string(bytes)
	return nil
}
func NewRf(rootPath, subPath string) *ResourceFile {
	return &ResourceFile{
		RootPath: rootPath,
		Path:     subPath,
	}

}

func (r *ResourceFile) Fill() error {
	path := filepath.Join(r.RootPath, r.Path)
	fi, err := os.Stat(path)
	if err != nil {
		if strings.Contains(err.Error(), "no such file or directory") {
			return nil
		}
		return err
	}
	r.Items = nil
	r.Name = fi.Name()
	r.HumanSize = ""
	r.Extension = ""
	r.ModTime = fi.ModTime()
	r.Mode = fi.Mode()
	r.IsDir = fi.IsDir()
	r.IsSymlink = IsSymlink(fi.Mode())
	if !fi.IsDir() { //如果是文件，则结束了
		r.Extension = filepath.Ext(fi.Name())
		r.Size = fi.Size()
		r.HumanSize = humanSize(fi.Size())
		return nil
	}

	//如果是文件夹 则递归读取
	var fs []os.DirEntry
	if fs, err = os.ReadDir(path); err == nil {
		for _, f := range fs {
			subPath := filepath.Join(r.Path, f.Name())
			s := NewRf(r.RootPath, subPath)
			err = s.Fill()
			if err != nil {
				return err
			}
			r.Items = append(r.Items, s)
			r.Size = r.Size + s.Size
		}
		r.HumanSize = humanSize(r.Size)
	} else {
		return err
	}

	return nil
}
func IsSymlink(mode os.FileMode) bool {
	return mode&os.ModeSymlink != 0
}
func (r *ResourceFile) Resize() {
	if r.IsDir {
		var s int64
		for _, item := range r.Items {
			item.Resize()
			s = s + item.Size
		}
		r.Size = s
	}
	r.HumanSize = humanSize(r.Size)
}

func humanSize(s int64) string {
	//units := []string{"B", "KiB", "MiB", "GiB", "TiB", "PiB", "EiB"}
	size := humanize.IBytes(uint64(s))
	return strings.ReplaceAll(size, "i", "")
	//ss := strings.Split(size)

}
