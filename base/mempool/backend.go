package mempool

import (
	"strconv"
	"time"

	"github.com/glimmerzcy/tide/base/config"
	"github.com/glimmerzcy/tide/base/message"
	"github.com/glimmerzcy/tide/tools/log"
)

type Backend struct {
	limit         int
	totalReceived int
	*BloomFilter

	blockSize    int
	length       int
	insertBuffer chan TXs
	poolBuffer   chan TXs
	getBuffer    chan TXs
	getSignal    chan int
	blockBuffer  TXs
	totalSaved   int

	txBuffers []chan TX

	start       bool
	startSignal chan bool
}

const InsertBufferSize = 10000
const GetBufferSize = 100

// const TXBuffersSize = 64
const TXBuffersSize = 4
const TXBufferSize = 10

// TXNumPerTime is the number of txs generated pre time, locally
const TXNumPerTime = 10

type TX = *message.Transaction
type TXs = []*message.Transaction

func NewBackend(limit int) *Backend {
	b := &Backend{
		BloomFilter:  NewBloomFilter(),
		limit:        limit,
		blockSize:    config.Configuration.BSize,
		length:       0,
		insertBuffer: make(chan TXs, InsertBufferSize),
		poolBuffer:   make(chan TXs, limit/config.Configuration.BSize+GetBufferSize),
		getBuffer:    make(chan TXs, GetBufferSize),
		getSignal:    make(chan int),
		totalSaved:   0,
		txBuffers:    make([]chan TX, TXBuffersSize),

		start:       false,
		startSignal: make(chan bool),
	}

	// collect remote tx, uncomment to use
	for i := 0; i < TXBuffersSize; i++ {
		go b.collect(i)
	}

	// generate tx locally
	//go b.generate()

	// put txs to block buffer, and pass it to replica
	go b.dispatch()

	return b
}

func (b *Backend) insertBack(txn TX) {
	//if txn == nil {
	//	return
	//}
	//b.totalReceived++
	//log.Infof("put to %v", txn.Timestamp.UnixMicro()&(TXBuffersSize-1))
	b.txBuffers[txn.Timestamp.UnixMicro()&(TXBuffersSize-1)] <- txn
	//b.insertBuffer <- txn
}

func (b *Backend) insertBatch(txs TXs) {
	b.insertBuffer <- txs
}

func (b *Backend) generate() {
	<-b.startSignal

	bConfig := config.Configuration.Benchmark
	payload := config.Configuration.PayloadSize

	throttle := bConfig.Throttle
	interval := time.Second / time.Duration(throttle) * TXNumPerTime

	start := time.Now()
	stop := start
	cnt := 0
	for {
		txs := make(TXs, 0, TXNumPerTime)
		for i := 0; i < TXNumPerTime; i++ {
			var req message.Transaction
			req.Command.Value = make([]byte, payload)
			req.Timestamp = time.Now()
			req.ID = strconv.Itoa(cnt)
			cnt++

			txs = append(txs, &req)
		}
		b.insertBuffer <- txs

		stop = stop.Add(interval)
		for time.Now().Sub(stop) < 0 {
		}

		if cnt%throttle == 0 {
			log.Infof("generate %v txs locally in %v seconds", cnt, stop.Sub(start).Seconds())
		}
	}
}

func (b *Backend) collect(x int) {
	b.txBuffers[x] = make(chan TX, InsertBufferSize)
	buffer := make(TXs, 0, TXBufferSize)
	for tx := range b.txBuffers[x] {
		//tx := <-b.txBuffers[x]
		buffer = append(buffer, tx)
		if len(buffer) >= TXBufferSize {
			//log.Infof("%v %v", x, len(buffer))
			b.insertBuffer <- buffer
			buffer = make(TXs, 0, TXBufferSize)
		}
	}
}

func (b *Backend) size() int {
	return b.length
}

func (b *Backend) newBlockBuffer() {
	b.blockBuffer = make([]*message.Transaction, 0, b.blockSize)
}

func (b *Backend) poolBlockBuffer() {
	b.length += len(b.blockBuffer)
	b.totalSaved += len(b.blockBuffer)
	b.poolBuffer <- b.blockBuffer
	b.newBlockBuffer()
}

func (b *Backend) dispatch() {
	b.newBlockBuffer()
	for {
		select {
		case txs := <-b.insertBuffer:
			if b.length >= b.limit {
				continue
			}
			b.blockBuffer = append(b.blockBuffer, txs...)
			if len(b.blockBuffer) >= b.blockSize {
				b.poolBlockBuffer()
			}
		//	you can set a goroutine to progress the block buffer to speed up
		case <-b.getSignal:
			if len(b.poolBuffer) == 0 {
				b.poolBlockBuffer()
			}
			batch := <-b.poolBuffer
			log.Infof("proposal require: %v, saved: %v, has: %v, given: %v", b.blockSize, b.totalSaved, b.length, len(batch))
			b.length -= len(batch)
			b.getBuffer <- batch
		}
	}
}

func (b *Backend) some(n int) []*message.Transaction {
	// start to generate tx
	//if !b.start {
	//	b.start = true
	//	b.startSignal <- true
	//}
	//if len(b.getBuffer) == 0 {
	//	b.getSignal <- 1
	//}
	//batch := <-b.getBuffer
	//log.Infof("proposal require: %v, saved: %v, has: %v, given: %v", n, b.totalSaved, b.length, len(batch))
	//log.Infof("received: %v, saved: %v", b.totalReceived, b.totalSaved)

	b.getSignal <- 1
	batch := <-b.getBuffer
	return batch
}

func (b *Backend) addToBloom(id string) {
	b.Add(id)
}
