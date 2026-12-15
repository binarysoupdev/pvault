package remote

import (
	"io"
)

type Client struct {
	io.ReadWriteCloser
}

func NewClient(conn io.ReadWriteCloser) Client {
	return Client{
		ReadWriteCloser: conn,
	}
}
