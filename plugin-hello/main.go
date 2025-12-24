package main

import (
	"github.com/ipwnpancakes/go-test-plugin/shared"

	"github.com/hashicorp/go-plugin"
)

type HelloGreeter struct{}

func (g *HelloGreeter) Greet() string { return "Hello from the plugin!" }

func main() {
	greeter := &HelloGreeter{}
	plugin.Serve(&plugin.ServeConfig{
		HandshakeConfig: shared.HandshakeConfig,
		Plugins: map[string]plugin.Plugin{
			"greeter": &shared.GreeterPlugin{Impl: greeter},
		},
	})
}
