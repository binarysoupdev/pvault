package vault

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
)

func (v Vault) LogPath() string {
	return filepath.Join(v.Path, "log.txt")
}

func (v *Vault) openLog() error {
	var err error

	v.logFile, err = os.OpenFile(v.LogPath(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0666)
	if err != nil {
		return fmt.Errorf("error opening log: %s", err)
	}

	v.Log = log.New(v.logFile, "", log.Ldate|log.Ltime)
	return nil
}
