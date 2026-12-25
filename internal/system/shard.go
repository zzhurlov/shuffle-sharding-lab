package system

import (
	"fmt"

	"github.com/zzhurlov/shuffle-sharding-lab/internal/client"
	"github.com/zzhurlov/shuffle-sharding-lab/internal/server"
)

type Shard struct {
	ID         int
	Servers    []*server.VirtualServer
	Clients    []*client.Client
	currentCap int
	down       bool
}

func newShard(id, shardSize int) *Shard {
	return &Shard{ID: id, Servers: make([]*server.VirtualServer, 0, shardSize), Clients: make([]*client.Client, 0)}
}

func (sh *Shard) AddServer(server *server.VirtualServer) error {
	sh.Servers = append(sh.Servers, server)
	sh.currentCap += server.Cap
	return nil
}

func (sh *Shard) AddClient(client *client.Client) error {
	if sh.down {
		return fmt.Errorf("shard is down")
	}
	sh.Clients = append(sh.Clients, client)
	
	sh.currentCap -= client.RPS
	if sh.currentCap < 0 {
		sh.down = true
	}
	return nil
}
