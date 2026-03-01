package tide

import (
	"flag"
	"github.com/glimmerzcy/tide/base/config"
	"github.com/glimmerzcy/tide/tools/bls"
	"github.com/glimmerzcy/tide/tools/log"
	"net/http"
)

func Init() {
	flag.Parse()
	log.Setup()
	config.Configuration.Load()
	http.DefaultTransport.(*http.Transport).MaxIdleConnsPerHost = 1000
	bls.Init()
}
