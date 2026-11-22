package commands

import (
	"os"
	"path/filepath"
)

func populateShgit(shPath string) error {
	// parent := filepath.Dir(shPath)
	objectsDir := filepath.Join(shPath, "objects")
	config := filepath.Join(shPath, "config")
	index := filepath.Join(shPath, "index")
	head := filepath.Join(shPath, "head")
	refsDir := filepath.Join(shPath, "refs")

	fileSlc := []string{objectsDir, config, index, head, refsDir}
	for _, file := range fileSlc {
		err := os.Mkdir(file, 0664)
		if err != nil {
			return err
		}
	}
}
