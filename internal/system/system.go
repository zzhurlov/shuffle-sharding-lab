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
	Shards     map[int]*Shard
	
	options    SystemOptions
}

type SystemOptions struct {
	Strategy     Strategy
	ShardSize    int
	ShardsAmount int
}

func New(serversCount, shardSize, capPerServer, maxOverlap int, strategy Strategy) *System {
	pool := make([]*server.VirtualServer, 0, serversCount)
	for i := range serversCount {
		s := server.New(i, fmt.Sprintf("ns%d.lab.test", i), capPerServer)
		pool = append(pool, s)
	}

	shardsAmount := serversCount / shardSize
	shards := make(map[int]*Shard)

	var choosenStrategy Strategy
	switch strategy {
	case RegularStrategy:
		doRegularStrategy(shards, pool, shardsAmount, shardSize)
		choosenStrategy = RegularStrategy
	case ShuffleStrategy:
		// all the work takes place during client addition
		choosenStrategy = ShuffleStrategy
	default:
		choosenStrategy = NoneStrategy
	}

	return &System{ServerPool: pool, Shards: shards, options: SystemOptions{
		Strategy: choosenStrategy,
		ShardSize: shardSize,
		ShardsAmount: shardsAmount,
	}}
}

func doRegularStrategy(shards map[int]*Shard, pool []*server.VirtualServer, shardsAmount, shardSize int) {
	for i := range shardsAmount {
		sh := newShard(i, shardSize)
		shards[i] = sh
	}
	
	for _, s := range pool {
		shardId := int(uint64(s.ID) % uint64(shardsAmount))
		sh := shards[shardId]
		sh.AddServer(s)
	}
}
