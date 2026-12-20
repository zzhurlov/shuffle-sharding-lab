package main

import (
	"github.com/zzhurlov/shuffle-sharding-lab/internal/system"
)

func main() {
	serversCount := 8
	shardSize := 2
	capPerServer := 400 // rps

	// init system with DNS servers
	sys := system.New(serversCount, shardSize, capPerServer, system.RegularStrategy)
	sys.Describe()
	// add clients

	// run load testing
}
