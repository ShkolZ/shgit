package commands

import (
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"

	"github.com/shkolz/shgit/internal/cerrors"
)

func initRepo(args ...string) error {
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
	err = os.Mkdir(shgitDir, 0755)
	if err != nil {
		cerrors.ErrorExit(err)
	}

	h := newHelper(shgitDir)
	err = h.populateShgit()
	if err != nil {
		return err
	}

	fmt.Printf("Initialized Shgit repo in %v\n", shgitDir)
	return nil
}

func hashObject(args ...string) error {
	for _, arg := range args {
		f, err := os.Open(arg)
		if err != nil {
			fmt.Println(err)
			continue
		}
		hash, _, err := hashFile(f)
		if err != nil {
			fmt.Println(err)
			continue
		}
		fmt.Println(hex.EncodeToString(hash))
	}
	return nil
}

func add(args ...string) error {
	shgitDir, err := getShgit()
	if err != nil {
		return err
	}
	h := newHelper(shgitDir)
	for _, target := range args {
		if target == "." {
			err := h.addAll(".")
			if err != nil {
				return err
			}
		}
		h.addFile(target)
	}
	return nil
}

// func log() error {

// }

// func commit() error {

// }
