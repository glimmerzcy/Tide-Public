package node

import (
	"encoding/json"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"sync"
	"time"

	"github.com/glimmerzcy/tide/base/config"
	"github.com/glimmerzcy/tide/base/message"
	"github.com/glimmerzcy/tide/tools/log"
)

// http request header names
const (
	HTTPClientID  = "Id"
	HTTPCommandID = "Cid"
)

var ppFree = sync.Pool{
	New: func() interface{} {
		return make(chan message.TransactionReply, 1)
	},
}

// serve serves the http REST API request from clients
func (n *node) http() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", n.handleRoot)
	mux.HandleFunc("/query", n.handleQuery)
	mux.HandleFunc("/slow", n.handleSlow)
	mux.HandleFunc("/flaky", n.handleFlaky)
	mux.HandleFunc("/crash", n.handleCrash)

	mux.HandleFunc("/heartbeat", n.handleHeartbeat)

	// http string should be in form of ":8080"
	ip, err := url.Parse(config.Configuration.HTTPAddrs[n.id])
	if err != nil {
		log.Fatal("http url parse error: ", err)
	}
	port := ":" + ip.Port()
	n.server = &http.Server{
		Addr:    port,
		Handler: mux,
	}
	log.Info("http server starting on ", port)
	err = n.server.ListenAndServe()
	if err != nil {
		log.Fatal(err)
		os.Exit(0)
	}
}

// do nothing, just make sure node is alive
func (n *node) handleHeartbeat(_ http.ResponseWriter, _ *http.Request) {
	n.handleTxs(nil)
}

func (n *node) handleQuery(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	var query message.Query
	query.C = make(chan message.QueryReply)
	n.MessageChan <- query
	reply := <-query.C
	_, err := io.WriteString(w, reply.Info)
	if err != nil {
		log.Error(err)
	}
}

func (n *node) processReq(req message.Transaction, r *http.Request) {
	req.C = ppFree.Get().(chan message.TransactionReply)
	req.NodeID = n.id
	req.Timestamp = time.Now()
	req.ID = r.RequestURI
	n.TxChan <- req
}

func (n *node) handleRoot(w http.ResponseWriter, r *http.Request) {
	//var req message.Transaction
	defer r.Body.Close()

	// 限制读取大小，防止 OOM（例如 4MB）
	r.Body = http.MaxBytesReader(w, r.Body, 4<<20)

	var txs []*message.Transaction
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(&txs); err != nil {
		if err == io.EOF {
			http.Error(w, "empty body", http.StatusBadRequest)
			return
		}
		http.Error(w, "bad request: "+err.Error(), http.StatusBadRequest)
		return
	}
	// 现在 txs 可用
	w.WriteHeader(http.StatusOK)

	n.handleTxs(txs)
}

func (n *node) handleCrash(w http.ResponseWriter, r *http.Request) {
	n.Socket.Crash(config.GetConfig().Crash)
}

func (n *node) handleSlow(w http.ResponseWriter, r *http.Request) {
	//t, err := strconv.Atoi(r.URL.Query().Get("t"))
	//if err != nil {
	//	log.Error(err)
	//	http.Error(w, "invalide time", http.StatusBadRequest)
	//	return
	//}
	//d, err := strconv.Atoi(r.URL.Query().Get("d"))
	//if err != nil {
	//	log.Error(err)
	//	http.Error(w, "invalide time", http.StatusBadRequest)
	//	return
	//}
	for id, _ := range config.GetConfig().HTTPAddrs {
		n.Socket.Slow(id, rand.Intn(config.GetConfig().Slow), 10)
	}
}

func (n *node) handleFlaky(w http.ResponseWriter, r *http.Request) {
	for id, _ := range config.GetConfig().HTTPAddrs {
		n.Socket.Flaky(id, 0.5, 10)
	}
}
