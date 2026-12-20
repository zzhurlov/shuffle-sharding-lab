package system

import (
	"fmt"

	"github.com/zzhurlov/shuffle-sharding-lab/internal/server"
)

type Strategy int

const (
	NoneStrategy    = iota
	RegularStrategy
	ShuffleStrategy
)

type System struct {
	ServerPool []*server.VirtualServer
	ShardSize  int
	Shards     map[int]*Shard
	Strategy   Strategy
}

type Shard struct {
	ID        int
	Servers   []*server.VirtualServer
}

func newShard(id, shardSize int) *Shard {
	return &Shard{ID: id, Servers: make([]*server.VirtualServer, 0, shardSize)}
}

func (sh *Shard) AddServer(server *server.VirtualServer) {
	sh.Servers = append(sh.Servers, server)
}

func New(serversCount, shardSize, capPerServer int, strategy Strategy) *System {
	pool := make([]*server.VirtualServer, 0, serversCount)
	for i := range serversCount {
		s := server.New(i, fmt.Sprintf("ns%d.lab.test", i), capPerServer)
		pool = append(pool, s)
	}

	var shardsAmount int
	shards := make(map[int]*Shard)
	
	if shardSize != 0 {
		shardsAmount = serversCount / shardSize
		for i := range shardsAmount {
			sh := newShard(i, shardSize)
			shards[i] = sh
		}
	}

	var choosenStrategy Strategy
	switch strategy {
	case RegularStrategy:
		doRegularStrategy(shards, pool, shardsAmount)
		choosenStrategy = RegularStrategy
	case ShuffleStrategy:
	default:
	}

	return &System{ServerPool: pool, ShardSize: shardSize, Shards: shards, Strategy: choosenStrategy}
}

func (sys *System) Describe() {
	fmt.Println("---Virtual Servers---")
	for _, s := range sys.ServerPool {
		fmt.Printf("name:%s cap:%d\n", s.Name, s.Cap)
	}
	fmt.Printf("\n---Shards---\n")
	fmt.Printf("choosen strategy: %d\n", sys.Strategy)
	for _, sh := range sys.Shards {
		fmt.Printf("Shard %d\n", sh.ID)
		for _, s := range sh.Servers {
			fmt.Println(s.Name)
		}
	}
}

func doRegularStrategy(shards map[int]*Shard, pool []*server.VirtualServer, shardsAmount int) {
	for _, s := range pool {
		shardId := int(uint64(s.ID) % uint64(shardsAmount))
		sh := shards[shardId]
		sh.AddServer(s)
	}
}
