package main

import (
	"log"
	"os/exec"

	"github.com/hashicorp/go-plugin"

	"github.com/ipwnpancakes/go-test-plugin/shared"
)

func main() {
	client := plugin.NewClient(&plugin.ClientConfig{
		HandshakeConfig: shared.HandshakeConfig,
		Plugins: map[string]plugin.Plugin{
			"greeter": &shared.GreeterPlugin{},
		},
		Cmd:     exec.Command("./plugins/hello-plugin"),
		Managed: true,
	})
	defer client.Kill()

	RPCClient, err := client.Client()
	if err != nil {
		panic(err)
	}

	raw, err := RPCClient.Dispense("greeter")
	if err != nil {
		panic(err)
	}

	greeter := raw.(shared.Greeter)
	log.Println("GOT RESPONSE WOOO: " + greeter.Greet())
}
