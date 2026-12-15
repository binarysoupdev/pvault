package vault

import (
	"slices"
)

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
