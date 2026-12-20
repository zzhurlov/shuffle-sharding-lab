package system

import (
	"github.com/zzhurlov/shuffle-sharding-lab/internal/client"
	"github.com/zzhurlov/shuffle-sharding-lab/internal/server"
)

type Shard struct {
	ID        int
	Servers   []*server.VirtualServer
	Clients   []*client.Client
}

func newShard(id, shardSize int) *Shard {
	return &Shard{ID: id, Servers: make([]*server.VirtualServer, 0, shardSize), Clients: make([]*client.Client, 0)}
}

func (sh *Shard) AddServer(server *server.VirtualServer) {
	sh.Servers = append(sh.Servers, server)
}

func (sh *Shard) AddClient(client *client.Client) {
	sh.Clients = append(sh.Clients, client)
}
