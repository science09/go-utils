package utils

import (
	"fmt"
	"github.com/apulisai/sdk/go-utils/logging"
	"path/filepath"
	"testing"
)

func TestFiles(t *testing.T) {
	dir, file := filepath.Split("tmp/dhjskad/FETCH_HEAD")
	logging.Info().Str("dir", dir).Str("file", file).Send()
}
func TestFileObject(t *testing.T) {
	child := &FileObject{
		Subpath: "go-labs",
		Name:    "go-labs",
		IsDir:   true,
		Child:   nil,
	}
	err := child.ReadChild("/root/apulis/tmp")
	if err != nil {
		panic(err)
	}
	printFile(*child)
	child.CopySelf("/root/apulis/tmp", "/root/apulis/tmp1")
}
func printFile(fileObj FileObject) {
	fmt.Println(fileObj.Subpath, " ", fileObj.Name, " ", fileObj.IsDir)
	if len(fileObj.Child) != 0 {
		for _, file := range fileObj.Child {
			printFile(*file)
			//fmt.Println(file.Subpath, " ", file.Name, " ", file.IsDir)
		}
	}
}

func TestDeepFiles(t *testing.T) {
	files := []string{
		"a/b/c/d",
		"a/b/d",
		"b/c/d/e",
		"a/b/c/d/e",
	}
	root := BuildFileObject(files)
	logging.Info().Interface("root", root).Send()
	//row := len(files)
	//filemap := make([][]string, row)
	//column := 0
	//for i, filepath := range files {
	//	fs := strings.Split(filepath, "/")
	//	tmp := len(fs)
	//	if filemap[i] == nil {
	//		filemap[i] = make([]string, tmp)
	//	}
	//	if column < tmp {
	//		column = tmp
	//	}
	//}
	//for i, filepath := range files {
	//	fs := strings.Split(filepath, "/")
	//	for j, filename := range fs {
	//		filemap[i][j] = filename
	//	}
	//}
	////objmap := map[string]*FileObject{}
	//root := &FileObject{
	//	Subpath: "",
	//	Name:    "",
	//	IsDir:   true,
	//	Child:   nil,
	//}
	//for i := 0; i < row; i++ {
	//	link := BuildLink(files[i], "/")
	//	link.Print()
	//	link.Check(root)
	//}
}
