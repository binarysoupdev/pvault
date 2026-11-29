package client

import (
	"pvault/remote/host"

	"github.com/binarysoupdev/go-extensions/errors"
)

func (v VaultClient) SearchNames(term string) ([]string, error) {
	req := host.SearchRequest{
		Term: term,
	}
	if err := sendRequest(v, host.REQ_SEARCH, req); err != nil {
		return nil, err
	}

	res, err := readDataResponse[host.SearchResponse](v)
	if err != nil {
		return nil, errors.Chain(err, "error reading search response")
	}

	return res.Names, nil
}
