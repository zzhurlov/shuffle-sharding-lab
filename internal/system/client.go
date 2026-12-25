package system

import (
	"math/rand"
	"slices"

	"github.com/zzhurlov/shuffle-sharding-lab/internal/client"
	"github.com/zzhurlov/shuffle-sharding-lab/internal/utils"
)

func (sys *System) AddClient(c *client.Client) {
	switch sys.options.Strategy {
	case RegularStrategy:
		sys.addRegularClient(c)
	case ShuffleStrategy:
		sys.addShuffleClient(c)
	}
}

func (sys *System) addRegularClient(c *client.Client) {
	shardId := int(utils.Hash(c.Domain) % uint64(sys.options.ShardsAmount))
	sh := sys.Shards[shardId]
	sh.AddClient(c)
}

func (sys *System) addShuffleClient(c *client.Client) {	
	dupPool := slices.Clone(sys.ServerPool)

	hash := utils.Hash(c.Domain)
	r := rand.New(rand.NewSource(int64(hash)))
	r.Shuffle(len(dupPool), func(i, j int) {
		dupPool[i], dupPool[j] = dupPool[j], dupPool[i]
	})

	shServers := dupPool[:sys.options.ShardSize]
	sh := newShard(int(hash), sys.options.ShardSize)
	for _, s := range shServers {
		sh.AddServer(s)
	}

	sh.AddClient(c)
	sys.Shards[int(hash)] = sh
}
