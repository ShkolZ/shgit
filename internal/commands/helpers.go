package commands

import (
	"compress/zlib"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

const BUFF_SIZE int = 1024

func getShgit() (string, error) {
	curDir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	shgitDir := filepath.Join(curDir, ".shgit")
	info, err := os.Stat(shgitDir)
	switch {
	case err == nil:
		if info.Mode().IsRegular() {
			return "", fmt.Errorf(".shgit is a regular file should be a dir")
		}
	case errors.Is(err, fs.ErrNotExist):
		return "", fmt.Errorf("shgit repo not initialized")
	}
	return shgitDir, nil
}

type helper struct {
	shgitPath string
}

// Wrapper to get a new helper
func newHelper(shgitPath string) *helper {
	return &helper{shgitPath: shgitPath}
}

// Creates default directories for .shgit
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

// Builds the blob and adds it to the objects dir
func (h *helper) buildBlob(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return err
	}
	mode := info.Mode()
	hash, header, err := hashFile(f)
	if err != nil {
		return err
	}

	hashHex := hex.EncodeToString(hash)
	blobParent := hashHex[:2]
	blobName := hashHex[2:]
	blobParentPath := filepath.Join(h.shgitPath, "objects", blobParent)
	err = os.MkdirAll(blobParentPath, 0755)
	if err != nil {
		return err
	}
	blobFile, err := os.OpenFile(filepath.Join(blobParentPath, blobName), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return nil
		}
		return err
	}
	defer blobFile.Close()

	zw := zlib.NewWriter(blobFile)
	zw.Write(header)
	f.Seek(0, 0)
	io.Copy(zw, f)
	err = zw.Close()
	if err != nil {
		return err
	}

	err = h.addIndex(path, hashHex, mode)
	if err != nil {
		return err
	}

	return nil
}

// Adds path to index file
func (h *helper) addIndex(path string, hash string, mode fs.FileMode) error {
	indexPath := filepath.Join(h.shgitPath, "index")
	fmt.Println(indexPath)
	f, err := os.OpenFile(indexPath, os.O_RDWR|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	f.WriteString(fmt.Sprintf("100%o %v %v\n", mode, hash, path))
	return nil
}

func (h *helper) addFile(path string) error {
	info, err := os.Stat(path)
	switch {
	case err == nil:
		if info.Mode().IsRegular() {
			h.buildBlob(path)
		} else {
			return fmt.Errorf("file '%v' is not a regular file", path)
		}
	case err != nil:
		return err
	}
	return nil
}

func (h *helper) addAll(curDir string) error {
	filepath.WalkDir(curDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == ".shgit" {
			return filepath.SkipDir
		}
		if d.Type().IsRegular() {
			h.addFile(path)
		}
		return nil
	})
	return nil
}

// Returns hash, header and error
func hashFile(f *os.File) ([]byte, []byte, error) {

	info, _ := f.Stat()
	if !info.Mode().IsRegular() {
		return []byte{}, []byte{}, fmt.Errorf("Cannot hash as it's not a regular file")
	}
	prevSize := info.Size()
	header := []byte(fmt.Sprintf("blob %d\x00", prevSize))
	newSize := 0
	h := sha1.New()
	h.Write(header)
	//blob <size>\0<content>
	buf := make([]byte, BUFF_SIZE)
	for {
		n, err := f.Read(buf)
		if err != nil && err != io.EOF {
			return []byte{}, []byte{}, err
		}
		if n == 0 {
			break
		}
		newSize += n
		h.Write(buf[:n])
	}
	if prevSize != int64(newSize) {
		return []byte{}, []byte{}, fmt.Errorf("File changed between reads")
	}
	return h.Sum(nil), header, nil
}
