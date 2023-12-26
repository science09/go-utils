package utils

import (
	"fmt"
	"github.com/apulisai/sdk/go-utils/logging"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type FileObject struct {
	Subpath    string        `json:"subpath"` //文件的相对路径  包含文件名
	Name       string        `json:"name"`    //文件名
	IsDir      bool          `json:"isDir"`   //是否文件夹
	Child      []*FileObject `json:"child"`   //子文件 或 文件夹
	Size       int64         `json:"size"`
	HumanSize  string        `json:"humanSize"` //人类友好的单位
	Extension  string        `json:"extension"`
	ModTime    time.Time     `json:"modified"`
	Mode       os.FileMode   `json:"mode"`
	UpdateTime int64         `json:"updateTime"`
	IsSymlink  bool          `json:"isSymlink"`
}

func (receiver *FileObject) SourceFullPath(sourceRootPath string) string {
	return filepath.Join(sourceRootPath, receiver.Subpath)
}
func (receiver *FileObject) TargetFullPath(targetRootPath string) string {
	return filepath.Join(targetRootPath, receiver.Subpath)
}

func (receiver *FileObject) ReadChild(sourceRootPath string) error {
	sourcePath := receiver.SourceFullPath(sourceRootPath)
	isDir, err := FileIsDir(sourcePath)
	if err != nil {
		return err
	}
	if !isDir {
		return nil
	}

	files, err := ioutil.ReadDir(sourcePath)
	if err != nil {
		return err
	}

	var children []*FileObject
	for _, file := range files {
		child := &FileObject{}
		name := file.Name()
		subpath := filepath.Join(receiver.Subpath, name)
		child.Subpath = subpath
		child.Name = file.Name()
		child.ModTime = file.ModTime()
		child.Mode = file.Mode()
		child.UpdateTime = child.ModTime.UnixMilli()
		child.Extension = filepath.Ext(name)
		child.IsSymlink = IsSymlink(file.Mode())
		if file.IsDir() {
			child.IsDir = true
			err = child.ReadChild(sourceRootPath)
			if err != nil {
				return err
			}
		} else {
			child.Size = file.Size()
			child.HumanSize = humanSize(file.Size())
		}
		receiver.Size = receiver.Size + child.Size
		children = append(children, child)
	}
	receiver.HumanSize = humanSize(receiver.Size)
	receiver.Child = children
	return nil
}
func (receiver *FileObject) Resize() {
	if receiver.IsDir {
		var s int64
		for _, item := range receiver.Child {
			item.Resize()
			s = s + item.Size
		}
		receiver.Size = s
	}
	receiver.HumanSize = humanSize(receiver.Size)
}

// 如果没有child 并且是文件夹,则直接copy整个文件夹
// 如果有child,则遍历子文件
func (receiver *FileObject) CopySelf(sourceRootPath string, targetRootPath string) error {
	sourcePath := receiver.SourceFullPath(sourceRootPath)
	targertPath := receiver.TargetFullPath(targetRootPath)
	if len(receiver.Child) == 0 {
		isDir, err := FileIsDir(sourcePath)
		if err != nil {
			logging.Error(err).Send()
			return err
		}
		if isDir {
			err = CopyDir(sourcePath, targertPath)
			if err != nil {
				logging.Error(err).Send()
				return err
			}
		} else {
			err = CopyFile(sourcePath, targertPath)
			if err != nil {
				logging.Error(err).Send()
				return err
			}
		}
	} else {
		for _, fileObject := range receiver.Child {
			err := fileObject.CopySelf(sourceRootPath, targetRootPath)
			if err != nil {
				logging.Error(err).Send()
				return err
			}
		}
	}
	return nil
}

type Link struct {
	Subpath string
	Name    string
	Next    *Link
}

func BuildLink(str string, sep string) *Link {

	names := strings.Split(str, sep)
	if len(names) == 0 {
		return nil
	}
	link := &Link{
		Subpath: names[0],
		Name:    names[0],
		Next:    nil,
	}
	var next *Link = link
	for i, name := range names {
		if i == 0 {
			continue
		}
		next = next.AddNext(name, sep)
	}
	return link
}

func (link *Link) AddNext(name string, sep string) *Link {
	next := &Link{
		Subpath: link.Subpath + sep + name,
		Name:    name,
		Next:    nil,
	}
	link.Next = next
	return next
}
func (link *Link) Print() {
	fmt.Print(" ", link.Name)
	if link.Next != nil {
		link.Next.Print()
	}
}

func (link *Link) Check(root *FileObject) {
	exits := false
	var nextRoot *FileObject
	for _, file := range root.Child {
		if file.Subpath == link.Subpath {
			exits = true
			nextRoot = file
			break
		}
	}
	if !exits {
		nextRoot = &FileObject{
			Subpath: link.Subpath,
			Name:    link.Name,
			IsDir:   false,
			Child:   nil,
		}
		root.Child = append(root.Child, nextRoot)
	}
	next := link.Next
	if next != nil {
		next.Check(nextRoot)
	}
}

func BuildFileObject(filepaths []string) *FileObject {
	row := len(filepaths)
	if row == 0 {
		return nil
	}
	root := &FileObject{
		Subpath: "",
		Name:    "",
		IsDir:   true,
		Child:   nil,
	}
	for i := 0; i < row; i++ {
		link := BuildLink(filepaths[i], "/")
		link.Check(root)
	}
	return root
}
