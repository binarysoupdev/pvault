package host

import (
	"github.com/binarysoupdev/cryptool/net/conn"
	"github.com/binarysoupdev/go-extensions/errors"
	"github.com/binarysoupdev/got-style/style"
)

type SearchRequest struct {
	Term string
}

type SearchResponse struct {
	Names []string
}

func (h Host) handleSearch(c *conn.Conn) error {
	style.Info.Println("[=] received SEARCH request")

	req, err := parseRequest[SearchRequest](c)
	if err != nil {
		return errors.Chain(err, "error parsing search request")
	}

	names, _ := h.Vault.SearchNames(req.Term)
	style.Info.Printf("[=] %d names found for term \"%s\"\n", len(names), req.Term)

	res := SearchResponse{
		Names: names,
	}
	if err := sendJSONResponse(c, res); err != nil {
		return errors.Chain(err, "error sending search response")
	}

	return nil
}
