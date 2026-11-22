package commands

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/shkolz/shgit/internal/cerrors"
)

func initRepo() error {
	curDir, err := os.Getwd()
	if err != nil {
		cerrors.ErrorExit(err)
	}
	entries, err := os.ReadDir(curDir)
	if err != nil {
		cerrors.ErrorExit(err)
	}
	for _, entry := range entries {
		if entry.Name() == ".shgit" && entry.IsDir() {
			return fmt.Errorf("shgit repository already initialized\n")
		}
	}
	shgitDir := filepath.Join(curDir, ".shgit")
	err = os.Mkdir(shgitDir, 0664)
	if err != nil {
		cerrors.ErrorExit(err)
	}

	populateShgit(shgitDir)

	fmt.Printf("Initialized Shgit repo in %v\n", shgitDir)
	return nil
}

// func add() error {

// }

// func log() error {

// }

// func commit() error {

// }
