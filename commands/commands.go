package commands

import (
	"errors"
	"strconv"
	"strings"
	"vc/workdir"
)

type Commit struct {
	Message string
	File    map[string]string
}

type Status struct {
	ModifiedFiles []string
	StagedFiles   []string
}

type VC struct {
	wd          *workdir.WorkDir
	commits     []Commit
	stagedFiles map[string]string
	lastcommits map[string]string
}

func Init(wd *workdir.WorkDir) *VC {
	return &VC{
		wd:          wd,
		commits:     make([]Commit, 0),
		stagedFiles: make(map[string]string),
		lastcommits: make(map[string]string),
	}
}

func (vc *VC) GetWorkDir() *workdir.WorkDir {
	return vc.wd
}

func (vc *VC) Add(paths ...string) {
	allFiles := vc.wd.ListFilesRoot()
	for _, path := range paths {
		for _, f := range allFiles {
			if f == path {
				content, err := vc.wd.CatFile(path)
				if err == nil {
					vc.stagedFiles[path] = content
				}
			}
		}
	}
}

func (vc *VC) AddAll() {
	for _, f := range vc.wd.ListFilesRoot() {
		content, err := vc.wd.CatFile(f)
		if err == nil {
			vc.stagedFiles[f] = content
		}
	}
}

func (vc *VC) Commit(message string) {
	commit := Commit{
		Message: message,
		File:    make(map[string]string),
	}

	for path, content := range vc.lastcommits {
		commit.File[path] = content
	}

	for path := range vc.stagedFiles {
		content, err := vc.wd.CatFile(path)
		if err == nil {
			commit.File[path] = content
		}
	}
	vc.commits = append(vc.commits, commit)
	vc.lastcommits = make(map[string]string)
	for path, content := range commit.File {
		vc.lastcommits[path] = content
	}

	vc.stagedFiles = make(map[string]string)
}

func unique(s []string) []string {
	m := make(map[string]bool)
	out := []string{}
	for _, v := range s {
		if !m[v] {
			m[v] = true
			out = append(out, v)
		}
	}
	return out
}

func (vc *VC) Status() *Status {
	modified := []string{}
	staged := []string{}

	allFiles := vc.wd.ListFilesRoot()

	if len(vc.commits) == 0 {
		// Only staged files exist
		for path := range vc.stagedFiles {
			staged = append(staged, path)
		}
		return &Status{
			ModifiedFiles: []string{},
			StagedFiles:   unique(staged),
		}
	}

	for _, path := range allFiles {
		content, _ := vc.wd.CatFile(path)
		last, committed := vc.lastcommits[path]
		stagedContent, isStaged := vc.stagedFiles[path]

		if isStaged {
			staged = append(staged, path)
			if content != stagedContent {
				modified = append(modified, path)
			}
			continue
		}

		if !committed {
			modified = append(modified, path)
		} else if content != last {
			modified = append(modified, path)
		}
	}

	return &Status{
		ModifiedFiles: unique(modified),
		StagedFiles:   unique(staged),
	}
}

func (vc *VC) Log() []string {
	logs := make([]string, 0, len(vc.commits))
	for _, commit := range vc.commits {
		logs = append(logs, commit.Message)
	}

	for i, j := 0, len(logs)-1; i < j; i, j = i+1, j-1 {
		logs[i], logs[j] = logs[j], logs[i]
	}

	return logs
}

func (vc *VC) Checkout(ref string) (*workdir.WorkDir, error) {
	if len(ref) == 0 {
		return nil, errors.New("ref is empty")
	}

	count := 0
	if strings.HasPrefix(ref, "~") {
		numStr := ref[1:]
		if numStr == "" {
			count = 1
		} else {
			num, err := strconv.Atoi(numStr)
			if err != nil {
				return nil, errors.New("invalid ref format")
			}
			count = num
		}
	} else {
		for _, ch := range ref {
			if ch == '^' {
				count++
			}
		}
	}

	targetIndex := len(vc.commits) - 1 - count
	if targetIndex < 0 {
		return workdir.InitEmptyWorkDir(), nil
	}
	if targetIndex >= len(vc.commits) {
		return nil, errors.New("no such commit")
	}

	targetCommit := vc.commits[targetIndex]
	newWD := workdir.InitEmptyWorkDir()
	for path, content := range targetCommit.File {
		newWD.CreateFile(path)
		newWD.WriteToFile(path, content)
	}

	return newWD, nil
}
