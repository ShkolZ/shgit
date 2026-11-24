package commands

import (
	"fmt"
	"os"
	"path/filepath"
)

type helper struct {
	shgitPath string
}

func newHelper(shgitPath string) *helper {
	return &helper{shgitPath: shgitPath}
}

func (h *helper) populateShgit() error {
	// parent := filepath.Dir(shPath)
	objectsDir := filepath.Join(h.shgitPath, "objects")
	config := filepath.Join(h.shgitPath, "config")
	index := filepath.Join(h.shgitPath, "index")
	head := filepath.Join(h.shgitPath, "HEAD")
	refsDir := filepath.Join(h.shgitPath, "refs")
	fileSlc := []string{config, index, head}

	for _, file := range fileSlc {
		_, err := os.Create(file)
		if err != nil {
			return err
		}
	}

	err := os.Mkdir(refsDir, 0755)
	if err != nil {
		return err
	}

	headsDir := filepath.Join(refsDir, "heads")
	err = os.Mkdir(headsDir, 0755)
	if err != nil {
		return err
	}

	err = os.Mkdir(objectsDir, 0755)
	if err != nil {
		return err
	}

	f, err := os.OpenFile(head, os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	h.setHead(f, "main")

	return nil
}

func (h *helper) setHead(f *os.File, head string) error {
	headsDir := filepath.Join(h.shgitPath, "refs/heads/")

	entries, err := os.ReadDir(headsDir)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if entry.Name() == head {
			f.WriteString(fmt.Sprintf("ref: /refs/heads/%v", head))
			return nil
		}
	}
	if head == "main" {
		f.WriteString(fmt.Sprintf("ref: /refs/heads/%v", head))
		return nil
	} else {
		return fmt.Errorf("Couldn't find the head")
	}
}
