package main

import (
	"flag"
	"fmt"
	"github.com/glimmerzcy/tide"
	"github.com/glimmerzcy/tide/base/config"
	"net/http"
	"sync"
	"time"
)

// start stop
var mode = flag.String("mode", "start", "")

func main() {
	tide.Init()

	// exit after duration
	//go func() {
	//	time.Sleep(time.Duration(config.GetConfig().Duration) * time.Second / 10 * 11)
	//	log.Error("heartbeat stopped due to max time, mode:", *mode)
	//	os.Exit(0)
	//}()

	var wg sync.WaitGroup
	httpAddrs := config.Configuration.HTTPAddrs
	for id, addr := range httpAddrs {
		wg.Add(1)
		go func(id, addr string) {
			for {
				_, err := http.Get(addr + "/heartbeat")
				if err != nil && *mode == "stop" {
					fmt.Printf("node %v stopped\n", id)
					wg.Done()
					return
				}
				if err == nil && *mode == "start" {
					fmt.Printf("node %v started\n", id)
					wg.Done()
					return
				}
				// sleep 0.1s
				time.Sleep(time.Millisecond * 100)
			}
		}(string(id), addr)
	}
	wg.Wait()
}
