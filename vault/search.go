package vault

import (
	"encoding/json"
	"io"
	"slices"

	"github.com/binarysoupdev/go-extensions/errors"
)

func (v Vault) SearchNames(term string) ([]string, error) {
	var matches []string

	if term == "" {
		matches = v.Map.GetNames()
	} else {
		matches = v.Map.SearchNames(term)
	}
	slices.Sort(matches)

	v.Log.Printf("%d matches found for search term \"%s\"\n", len(matches), term)
	return matches, nil
}

//==========================================================

const REQUEST_SEARCH = 0

type SearchRequest struct {
	Term string
}
type SearchResponse struct {
	Names []string
}

func (v Vault) HandleSearchRequest(req io.Reader, res io.Writer) error {
	search := SearchRequest{}

	if err := json.NewDecoder(req).Decode(&search); err != nil {
		return errors.Chain(err, "invalid search request")
	}

	names, _ := v.SearchNames(search.Term)

	if _, err := res.Write([]byte{0}); err != nil {
		return err
	}
	return json.NewEncoder(res).Encode(
		SearchResponse{
			Names: names,
		},
	)
}
