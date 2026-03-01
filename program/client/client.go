package main

import (
	"flag"

	"github.com/glimmerzcy/tide"
	"github.com/glimmerzcy/tide/base/config"
	"github.com/glimmerzcy/tide/tools/identity"
	"github.com/glimmerzcy/tide/tools/log"
)

var nodeID = flag.String("nodeId", "", "NodeID of the node")
var simulation = flag.Bool("sim", false, "simulation mode")

func initClient(id identity.NodeID, isByz bool) {
	log.Infof("client %v starting...", id)
	//if isByz {
	//	log.Infof("client %v is Byzantine", id)
	//	return
	//}

	httpAddrs := config.Configuration.HTTPAddrs
	log.Info(httpAddrs)

	concurrency := config.Configuration.Benchmark.Concurrency
	for i := 0; i < concurrency; i++ {
		addr := httpAddrs[id]
		s := NewSender(id, addr)
		go s.run()
	}
}

func main() {
	tide.Init()

	if *simulation {
		config.Simulation()
		for id := range config.GetConfig().Addrs {
			seqID := id.Node() - 1
			isByz := false
			if seqID != 0 && seqID%3 == 0 && seqID/3 <= config.GetConfig().Byz {
				isByz = true
			}
			go initClient(id, isByz)
		}
	} else {
		id := identity.NodeID(*nodeID)
		seqID := id.Node() - 1
		isByz := false
		if seqID != 0 && seqID%3 == 0 && seqID/3 <= config.GetConfig().Byz {
			isByz = true
		}
		go initClient(id, isByz)
	}

	select {}
}
