package workdir

import (
	"errors"
	"strings"
)

type WorkDir struct {
	files map[string]string
	dirs  map[string]bool
}

func InitEmptyWorkDir() *WorkDir {
	return &WorkDir{
		files: make(map[string]string),
		dirs:  make(map[string]bool),
	}
}

func NewWorkDir() *WorkDir {
	return &WorkDir{
		files: make(map[string]string),
		dirs:  make(map[string]bool),
	}
}

func (wd *WorkDir) CreateDir(path string) error {
	if len(path) == 0 {
		return errors.New("path is empty")
	}
	if wd.dirs[path] {
		return errors.New("directory already exists")
	}
	wd.dirs[path] = true
	return nil
}

func (wd *WorkDir) CreateFile(path string) error {
	if len(path) == 0 {
		return errors.New("path is empty")
	}
	if _, ok := wd.files[path]; ok {
		return errors.New("file already exists")
	}
	wd.files[path] = ""
	return nil
}

func (wd *WorkDir) WriteToFile(path, content string) error {
	if len(path) == 0 {
		return errors.New("path is empty")
	}
	if _, ok := wd.files[path]; !ok {
		return errors.New("no such file")
	}
	wd.files[path] = content
	return nil
}

func (wd *WorkDir) AppendToFile(path, content string) error {
	if _, ok := wd.files[path]; !ok {
		return errors.New("no such file")
	}
	wd.files[path] += content
	return nil
}

func (wd WorkDir) CatFile(path string) (string, error) {
	if content, ok := wd.files[path]; ok {
		return content, nil
	}
	return "", errors.New("no such file")
}

func (wd WorkDir) ListFilesRoot() []string {
	lst := make([]string, 0)
	for k := range wd.files {
		lst = append(lst, k)
	}
	return lst
}

func (wd WorkDir) ListFilesIn(dir string) ([]string, error) {
	if !wd.dirs[dir] {
		return nil, errors.New("no such directory")
	}
	result := make([]string, 0)
	for k := range wd.files {
		if strings.HasPrefix(k, dir+"/") {
			result = append(result, k)
		}
	}
	return result, nil
}

func (wd *WorkDir) Clone() *WorkDir {
	newFiles := make(map[string]string)
	for k, v := range wd.files {
		newFiles[k] = v
	}
	newDirs := make(map[string]bool)
	for k, v := range wd.dirs {
		newDirs[k] = v
	}
	return &WorkDir{
		files: newFiles,
		dirs:  newDirs,
	}
}

func (wd *WorkDir) GetAllFiles() map[string]string {
	result := make(map[string]string)
	for k, v := range wd.files {
		result[k] = v
	}
	return result
}
