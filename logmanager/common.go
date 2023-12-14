package logmanager

import "path"

const FilenameIndexSuffix = ".index"

func GetIndexFilename(name string) string {
	ext := path.Ext(name)
	onlyName := name[:len(name)-len(ext)]
	return onlyName + FilenameIndexSuffix
}

func TryGetPoFromIndex(name string) (string, bool) {
	ext := path.Ext(name)
	if ext == FilenameIndexSuffix {
		return name[:len(name)-len(ext)], true
	}
	return "", false
}
