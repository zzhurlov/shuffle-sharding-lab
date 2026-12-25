package system

import "fmt"

func (sys *System) Describe(capPerServer int) {
	fmt.Println("---Virtual Servers---")
	for _, s := range sys.ServerPool {
		fmt.Printf("name:%s\n", s.Name)
	}
	fmt.Printf("\n---Shards---\n")
	fmt.Printf("choosen strategy: %d\n", sys.options.Strategy)
	for _, sh := range sys.Shards {
		fmt.Printf("Shard %d, cap %d\n", sh.ID, capPerServer*len(sh.Servers))
		fmt.Println("\nClients")
		for _, c := range sh.Clients {
			fmt.Println(c.Domain)
		}
		fmt.Println("\nServers")
		for _, s := range sh.Servers {
			fmt.Println(s.Name)
		}
		fmt.Print("\n")
	}
}

func (sys *System) CheckLoad(capPerServer int) {
	fmt.Println("---Load---")
	for _, sh := range sys.Shards {
		if sh.down {
			fmt.Printf("Shard %d is down\n", sh.ID)
			continue
		}
		leftRPS := len(sh.Servers)*capPerServer - sh.currentCap
		fmt.Printf("Shard %d has load %d/%d\n", sh.ID, leftRPS, len(sh.Servers)*capPerServer)
	}
}
