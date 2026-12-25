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
}

func newShard(id, shardSize int) *Shard {
	return &Shard{ID: id, Servers: make([]*server.VirtualServer, 0, shardSize), Clients: make([]*client.Client, 0)}
}

func (sh *Shard) AddServer(server *server.VirtualServer) error {
	sh.Servers = append(sh.Servers, server)
	return nil
}

func (sh *Shard) AddClient(client *client.Client) error {
	sh.Clients = append(sh.Clients, client)
	leftServers := len(sh.Servers)

	for _, s := range sh.Servers {
		l := client.RPS/leftServers

		if res := s.Load + l; res > s.Cap {
			s.Down = true
			leftServers--
			if leftServers <= 0 {
				return fmt.Errorf("no alive servers left")
			}
			continue
		} else {
			s.Load = res
		}
	}
	return nil
}
