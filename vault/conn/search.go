package conn

import (
	"encoding/json"
	"io"
	"pvault/vault"

	"github.com/binarysoupdev/go-extensions/errors"
)

const (
	REQUEST_SEARCH_NAMES   = 1
	REQUEST_SEARCH_RECORDS = 2
)

type searchRequest struct {
	Term string
}

func (c Client) SearchNames(term string) ([]string, error) {
	req := searchRequest{
		Term: term,
	}

	if _, err := c.Write([]byte{REQUEST_SEARCH_NAMES}); err != nil {
		return nil, err
	}
	if err := json.NewEncoder(c).Encode(req); err != nil {
		return nil, err
	}

	if err := checkResponse(c); err != nil {
		return nil, err
	}

	res := []string{}
	if err := json.NewDecoder(c).Decode(&res); err != nil {
		return nil, errors.Chain(err, "error decoding search result")
	}
	return res, nil
}

func (h Host) handleSearchNamesRequest(conn io.ReadWriter) error {
	h.vault.Log.Println("[=] received search names request")
	req := searchRequest{}

	if err := json.NewDecoder(conn).Decode(&req); err != nil {
		return sendErrorResponse(conn, errors.Chain(err, "invalid search request"))
	}

	names, _ := h.vault.SearchNames(req.Term)

	if _, err := conn.Write([]byte{STATUS_OK}); err != nil {
		return err
	}
	return json.NewEncoder(conn).Encode(names)
}

func (c Client) SearchRecords(term string) ([]vault.SearchRecord, error) {
	req := searchRequest{
		Term: term,
	}

	if _, err := c.Write([]byte{REQUEST_SEARCH_RECORDS}); err != nil {
		return nil, err
	}
	if err := json.NewEncoder(c).Encode(req); err != nil {
		return nil, err
	}

	if err := checkResponse(c); err != nil {
		return nil, err
	}

	res := []vault.SearchRecord{}
	if err := json.NewDecoder(c).Decode(&res); err != nil {
		return nil, errors.Chain(err, "error decoding search result")
	}
	return res, nil
}

func (h Host) handleSearchRecordsRequest(conn io.ReadWriter) error {
	h.vault.Log.Println("[=] received search records request")
	req := searchRequest{}

	if err := json.NewDecoder(conn).Decode(&req); err != nil {
		return sendErrorResponse(conn, errors.Chain(err, "invalid search request"))
	}

	records, _ := h.vault.SearchRecords(req.Term)

	if _, err := conn.Write([]byte{STATUS_OK}); err != nil {
		return err
	}
	return json.NewEncoder(conn).Encode(records)
}
