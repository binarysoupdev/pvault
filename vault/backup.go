package vault

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

func (v Vault) Backup(path string) (string, int, error) {
	path = filepath.Join(path, time.Now().Format(time.DateTime))
	if err := os.Mkdir(path, 0755); err != nil {
		return "", 0, fmt.Errorf("error creating backup dir: %s", err)
	}

	n := 0
	for _, file := range v.backupFileList() {
		if _, err := os.Stat(file); err != nil {
			continue
		}

		if err := v.backupFile(path, file); err != nil {
			return path, n, fmt.Errorf("error backing file: %s", err)
		}
		n++
	}

	return path, n, nil
}

func (v Vault) backupFileList() []string {
	files := make([]string, 0, 2+len(v.Map))
	files = append(files, v.LogPath(), v.IndexPath())

	for _, id := range v.Map {
		files = append(files, v.RecordPath(id))
	}
	return files
}

func (Vault) backupFile(dest string, src string) error {
	s, err := os.Open(src)
	if err != nil {
		return err
	}
	defer s.Close()

	d, err := os.Create(filepath.Join(dest, filepath.Base(src)))
	if err != nil {
		return err
	}
	defer d.Close()

	_, err = io.Copy(d, s)
	return err
}
