package vault_flow

import (
	"github.com/binarysoupdev/go-commando/logger"
	"github.com/binarysoupdev/go-extensions/errors"
)

func SearchNames(v Vault, term string) ([]string, error) {
	names, err := v.SearchNames(term)
	if err != nil {
		logger.LogError(errors.Chain(err, "error searching names"))
		return nil, errors.Chain(err, "error searching names")
	}

	if len(names) == 0 {
		return nil, errors.New("no matches found")
	}

	return names, nil
}
