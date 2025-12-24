package shared

import (
	"net/rpc"

	"github.com/hashicorp/go-plugin"
)

// Greeter is the interface we want to expose
type Greeter interface {
	Greet() string
}

// RPCClient is how the Host talks to the Plugin
type RPCClient struct{ client *rpc.Client }

func (m *RPCClient) Greet() string {
	var resp string
	_ = m.client.Call("Plugin.Greet", new(interface{}), &resp)

	return resp
}

// RPCServer is how the Plugin listens to the Host
type RPCServer struct{ Impl Greeter }

func (m *RPCServer) Greet(args interface{}, resp *string) error {
	*resp = m.Impl.Greet()

	return nil
}

// Handshake helps the host and plugin confirm they can talk to each other
var HandshakeConfig = plugin.HandshakeConfig{
	ProtocolVersion:  1,
	MagicCookieKey:   "BASIC_PLUGIN",
	MagicCookieValue: "hello",
}

type GreeterPlugin struct{ Impl Greeter }

func (p *GreeterPlugin) Server(*plugin.MuxBroker) (interface{}, error) {
	return &RPCServer{Impl: p.Impl}, nil
}
func (GreeterPlugin) Client(b *plugin.MuxBroker, c *rpc.Client) (interface{}, error) {
	return &RPCClient{client: c}, nil
}
