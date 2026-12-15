package remote

import (
	"encoding/json"
	"io"

	"github.com/binarysoupdev/go-extensions/errors"
)

type searchRequest struct {
	Term string
}
type searchResponse struct {
	Names []string
}

func (c Client) SearchNames(term string) ([]string, error) {
	req := searchRequest{
		Term: term,
	}

	if _, err := c.Write([]byte{REQUEST_SEARCH}); err != nil {
		return nil, err
	}
	if err := json.NewEncoder(c).Encode(req); err != nil {
		return nil, err
	}

	if err := checkResponse(c); err != nil {
		return nil, err
	}

	res := searchResponse{}
	if err := json.NewDecoder(c).Decode(&res); err != nil {
		return nil, errors.Chain(err, "error decoding search result")
	}
	return res.Names, nil
}

func (h Host) handleSearchRequest(conn io.ReadWriter) error {
	h.vault.Log.Println("[=] received search request")
	req := searchRequest{}

	if err := json.NewDecoder(conn).Decode(&req); err != nil {
		return sendErrorResponse(conn, errors.Chain(err, "invalid search request"))
	}

	names, _ := h.vault.SearchNames(req.Term)
	res := searchResponse{
		Names: names,
	}

	if _, err := conn.Write([]byte{STATUS_OK}); err != nil {
		return err
	}
	return json.NewEncoder(conn).Encode(res)
}
