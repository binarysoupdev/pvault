package remote

import (
	"io"
)

type Client struct {
	io.ReadWriter
	io.Closer
}

func NewClient(conn io.ReadWriter, closer io.Closer) Client {
	return Client{
		ReadWriter: conn,
		Closer:     closer,
	}
}
