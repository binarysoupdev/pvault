package remote_flow

import (
	"pvault/vault"

	"github.com/binarysoupdev/go-extensions/errors"
)

func (c Client) SearchNames(term string) ([]string, error) {
	req := vault.SearchRequest{
		Term: term,
	}
	if err := writeRequest(c.Conn, vault.REQ_SEARCH, req); err != nil {
		return nil, err
	}

	res, err := readDataResponse[vault.SearchResponse](c.Conn)
	if err != nil {
		return nil, errors.Chain(err, "error reading search response")
	}

	return res.Names, nil
}
