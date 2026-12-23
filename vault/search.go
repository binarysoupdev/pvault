package vault

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"slices"
	"time"

	"github.com/google/uuid"
)

type SearchRecord struct {
	Name     string
	ID       uuid.UUID
	Modified time.Time
	Hash     string
}

func (v Vault) SearchNames(term string) ([]string, error) {
	var matches []string

	if term == "" {
		matches = v.Map.GetNames()
	} else {
		matches = v.Map.SearchNames(term)
	}
	slices.Sort(matches)

	v.Log.Printf("[=] %d matches found for search term \"%s\"\n", len(matches), term)
	return matches, nil
}

func (v Vault) SearchRecords(term string) ([]SearchRecord, error) {
	names, _ := v.SearchNames(term)
	records := make([]SearchRecord, 0, len(names))

	for _, name := range names {
		id := v.Map[name]

		bytes, err := os.ReadFile(v.RecordPath(id))
		if err != nil {
			continue
		}

		hash := sha256.Sum256(bytes)
		stat, _ := os.Stat(v.RecordPath(id))

		records = append(records, SearchRecord{
			Name:     name,
			ID:       id,
			Modified: stat.ModTime(),
			Hash:     hex.EncodeToString(hash[:]),
		})
	}
	return records, nil
}
