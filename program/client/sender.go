package main

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httputil"
	"os"
	"strconv"
	"time"

	"github.com/glimmerzcy/tide/base/config"
	"github.com/glimmerzcy/tide/base/db"
	"github.com/glimmerzcy/tide/base/message"
	"github.com/glimmerzcy/tide/tools/identity"
	"github.com/glimmerzcy/tide/tools/log"
)

type Sender struct {
	id       identity.NodeID
	httpAddr string
	*http.Client
}

func NewSender(id identity.NodeID, httpAddr string) *Sender {
	return &Sender{
		id:       id,
		httpAddr: httpAddr,
		Client:   &http.Client{},
	}
}

var errCnt int

func (s *Sender) run() {
	log.Info("Sender is running, addr:", s.httpAddr)
	bConfig := config.Configuration.Benchmark
	payload := config.Configuration.PayloadSize
	batchSize := config.Configuration.ReqBatchSize
	throttle := bConfig.Throttle

	batch := throttle / batchSize
	if batch == 0 {
		batch = 1
	}
	interval := time.Second / time.Duration(batch)

	start := time.Now()
	stop := start
	key := 0

	for {
		key++

		url := s.httpAddr + "/" + strconv.Itoa(key)
		txs := s.generateTXs(payload, batchSize, url)
		err := s.rest(url, txs)
		if err != nil {
			log.Error(err)
			errCnt++
			if errCnt > config.GetConfig().MaxErr {
				log.Error("client stopped due to max err, group:", *nodeID)
				os.Exit(0)
			}
		}

		stop = stop.Add(interval)
		sleep := stop.Sub(time.Now())
		if sleep > 0 {
			time.Sleep(sleep)
		}

		if key%batch == 0 {
			log.Infof("generate %v txs in %v seconds", key*batchSize, time.Now().Sub(start).Seconds())
		}
	}
}

func (s *Sender) rest(url string, txs []*message.Transaction) error {
	b, err := json.Marshal(txs)
	if err != nil {
		return err
	}

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(b))
	if err != nil {
		return err
	}
	//req.Header.Set(node.HTTPClientID, string(c.ID))
	//req.Header.Set(node.HTTPCommandID, strconv.Itoa(c.CID))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Connection", "keep-alive")
	//log.Debugf("The payload is %v",)

	rep, err := s.Client.Do(req)
	if err != nil {
		return err
	}
	defer rep.Body.Close()

	if rep.StatusCode == http.StatusOK {
		return nil
	}

	// http call failed
	dump, _ := httputil.DumpResponse(rep, true)
	log.Debugf("%q", dump)
	return errors.New(rep.Status)
}

func (s *Sender) generateTXs(payload, batchSize int, url string) []*message.Transaction {
	txs := make([]*message.Transaction, 0, batchSize)
	for i := 0; i < batchSize; i++ {
		value := make([]byte, payload)
		rand.Read(value)

		txs = append(txs, &message.Transaction{
			Command: db.Command{
				Value: value,
			},
			Properties: nil,
			Timestamp:  time.Now(),
			NodeID:     s.id,
			ID:         url,
			C:          nil,
		})
	}
	return txs
}
