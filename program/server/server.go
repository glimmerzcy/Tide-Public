package main

import (
	"flag"
	"github.com/glimmerzcy/tide"
	"github.com/glimmerzcy/tide/base/config"
	"github.com/glimmerzcy/tide/base/replica"
	"github.com/glimmerzcy/tide/tools/crypto"
	"github.com/glimmerzcy/tide/tools/identity"
	"github.com/glimmerzcy/tide/tools/log"
	"os"
	"time"
)

var algorithm = flag.String("algorithm", "hotstuff", "BFT consensus algorithm")
var nodeID = flag.String("nodeId", "", "NodeID of the node")
var simulation = flag.Bool("sim", false, "simulation mode")

func initReplica(id identity.NodeID, isByz bool) {
	log.Infof("node %v starting...", id)
	if isByz {
		log.Infof("node %v is Byzantine", id)
	}

	r := replica.NewReplica(id, *algorithm, isByz)
	r.Start()
}

func main() {
	tide.Init()
	// the private and public keys are generated here
	errCrypto := crypto.SetKeys()
	if errCrypto != nil {
		log.Fatal("Could not generate keys:", errCrypto)
	}

	// exit after duration
	go func() {
		time.Sleep(time.Duration(config.GetConfig().Duration) * time.Second)
		log.Error("server stopped due to max time, nodeID:", *nodeID)
		os.Exit(0)
	}()

	if *simulation {
		config.Simulation()
		for id := range config.GetConfig().Addrs {
			seqID := id.Node() - 1
			isByz := false
			if seqID != 0 && seqID%3 == 0 && seqID/3 <= config.GetConfig().Byz {
				isByz = true
			}
			go initReplica(id, isByz)
		}
	} else {
		id := identity.NodeID(*nodeID)
		seqID := id.Node() - 1
		isByz := false
		if seqID != 0 && seqID%3 == 0 && seqID/3 <= config.GetConfig().Byz {
			isByz = true
		}
		go initReplica(id, isByz)
	}

	// TODO add stop signal chan
	select {}
}
