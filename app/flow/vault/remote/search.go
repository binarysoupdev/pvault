package remote_flow

import (
	"pvault/net"
	"pvault/vault"

	"github.com/binarysoupdev/go-extensions/errors"
)

func (v Vault) SearchNames(term string) ([]string, error) {
	req := vault.SearchRequest{
		Term: term,
	}
	if err := writeRequest(v.Conn, vault.REQ_SEARCH, req); err != nil {
		return nil, err
	}

	res, err := net.ReadDataResponse[vault.SearchResponse](v.Conn)
	if err != nil {
		return nil, errors.Chain(err, "error reading search response")
	}

	return res.Names, nil
}
