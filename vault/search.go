package vault

import (
	"slices"

	"github.com/binarysoupdev/cryptool/net"
	"github.com/binarysoupdev/go-extensions/errors"
	"github.com/binarysoupdev/go-extensions/json"
)

type SearchRequest struct {
	Term string
}

type SearchResponse struct {
	Names []string
}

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

func (v Vault) HandleSearchRequest(c net.Conn) error {
	v.Log.Printf("[=] received search request from \"%s\"\n", c.RemoteAddr())

	body, err := readRequestBody(c)
	if err != nil {
		return err
	}
	req, err := json.Unmarshal[SearchRequest](body)
	if err != nil {
		return c.SendResultError(errors.Chain(err, "invalid search request"))
	}

	names, _ := v.SearchNames(req.Term)

	res := SearchResponse{
		Names: names,
	}
	bytes, _ := json.Marshal(res)

	if err := c.SendResultOK(); err != nil {
		return err
	}
	return c.WriteMessage(bytes)
}
