package main

import (
	"github.com/zzhurlov/shuffle-sharding-lab/internal/client"
	"github.com/zzhurlov/shuffle-sharding-lab/internal/system"
)

func main() {
	serversCount := 9
	shardSize := 3
	capPerServer := 400 // rps

	// init system with DNS servers
	sys := system.New(serversCount, shardSize, capPerServer, 0, system.ShuffleStrategy)
	sys.AddClient(&client.Client{
		Domain: "vk.com",
		RPS: 150,
	})
	sys.AddClient(&client.Client{
		Domain: "facebook.com",
		RPS: 150,
	})
	sys.AddClient(&client.Client{
		Domain: "youtube.com",
		RPS: 150,
	})
	sys.AddClient(&client.Client{
		Domain: "chatgpt.com",
		RPS: 150,
	})
	sys.Describe()
	// add clients

	// run load testing
}
