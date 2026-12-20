package system

import "fmt"

func (sys *System) Describe() {
	fmt.Println("---Virtual Servers---")
	for _, s := range sys.ServerPool {
		fmt.Printf("name:%s cap:%d rps\n", s.Name, s.Cap)
	}
	fmt.Printf("\n---Shards---\n")
	fmt.Printf("choosen strategy: %d\n", sys.options.Strategy)
	for _, sh := range sys.Shards {
		fmt.Printf("Shard %d\n", sh.ID)
		for _, s := range sh.Servers {
			fmt.Println(s.Name)
		}
	}
}
