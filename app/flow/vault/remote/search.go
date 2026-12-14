package remote_flow

import (
	"encoding/json"
	"pvault/vault"

	"github.com/binarysoupdev/go-extensions/errors"
)

func (v Vault) SearchNames(term string) ([]string, error) {
	req := vault.SearchRequest{
		Term: term,
	}

	if _, err := v.Write([]byte{vault.REQUEST_SEARCH}); err != nil {
		return nil, err
	}
	if err := json.NewEncoder(v).Encode(req); err != nil {
		return nil, err
	}

	if err := v.checkResponse(); err != nil {
		return nil, err
	}

	res := vault.SearchResponse{}
	if err := json.NewDecoder(v).Decode(&res); err != nil {
		return nil, errors.Chain(err, "error decoding search result")
	}
	return res.Names, nil
}
