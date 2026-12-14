package remote_flow

import (
	"net"
)

type Vault struct {
	net.Conn
}
