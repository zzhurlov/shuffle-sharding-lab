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
		fmt.Printf("Shard %d\n", sh.ID)
		fmt.Println("\nClients")
		for _, c := range sh.Clients {
			fmt.Println(c.Domain)
		}
		fmt.Println("\nServers")
		for _, s := range sh.Servers {
			if s.Down {
				fmt.Printf("%s is down((\n", s.Name)
				continue
			}
			fmt.Printf("%s, load:%d/%d\n", s.Name, s.Load, s.Cap)
		}
		fmt.Print("\n")
	}
}
