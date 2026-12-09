package remote_flow

import (
	"pvault/vault"

	"github.com/binarysoupdev/go-extensions/errors"
	"github.com/binarysoupdev/go-extensions/json"
)

func (v Vault) SearchNames(term string) ([]string, error) {
	req := vault.SearchRequest{
		Term: term,
	}
	if err := writeRequest(v.conn, vault.REQ_SEARCH, req); err != nil {
		return nil, err
	}

	if err := v.conn.CheckResult(); err != nil {
		return nil, err
	}
	bytes, err := v.conn.ReadMessage()
	if err != nil {
		return nil, err
	}

	res, err := json.Unmarshal[vault.SearchResponse](bytes)
	if err != nil {
		return nil, errors.Chain(err, "error decoding search result")
	}

	return res.Names, nil
}
