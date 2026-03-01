package replica

import (
	"encoding/gob"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/glimmerzcy/tide/base/blockchain"
	"github.com/glimmerzcy/tide/base/config"
	"github.com/glimmerzcy/tide/base/election"
	"github.com/glimmerzcy/tide/base/mempool"
	"github.com/glimmerzcy/tide/base/message"
	"github.com/glimmerzcy/tide/base/node"
	"github.com/glimmerzcy/tide/base/pacemaker"
	"github.com/glimmerzcy/tide/consensus/crackle"
	"github.com/glimmerzcy/tide/consensus/hotstuff"
	"github.com/glimmerzcy/tide/consensus/kauri"
	"github.com/glimmerzcy/tide/consensus/tide"
	"github.com/glimmerzcy/tide/tools/identity"
	"github.com/glimmerzcy/tide/tools/log"

	"go.uber.org/atomic"
)

var dataDir string

func init() {
	flag.StringVar(&dataDir, "data_dir", "data", "if empty, write data files in 'data' directory")
}

type Replica struct {
	node.Node
	Safety
	election.Election
	pd              *mempool.Producer
	pm              *pacemaker.Pacemaker
	start           chan bool // signal to start the node
	isStarted       atomic.Bool
	isByz           bool
	timer           *time.Timer // timeout for each view
	committedBlocks chan *blockchain.Block
	forkedBlocks    chan *blockchain.Block
	eventChan       chan interface{}

	/* for monitoring node statistics */
	Stats
}

// NewReplica creates a new replica instance
func NewReplica(id identity.NodeID, alg string, isByz bool) *Replica {
	r := new(Replica)
	r.Node = node.NewNode(id, isByz)
	if isByz {
		log.Infof("[%v] is Byzantine", r.ID())
	}
	if config.GetConfig().Master == "0" {
		r.Election = election.NewRotation(config.GetConfig().N())
	} else {
		r.Election = election.NewStatic(config.GetConfig().Master)
	}
	r.isByz = isByz
	r.pd = mempool.NewProducer()
	r.pm = pacemaker.NewPacemaker(config.GetConfig().N())
	r.start = make(chan bool)
	r.eventChan = make(chan interface{})
	r.committedBlocks = make(chan *blockchain.Block, 100)
	r.forkedBlocks = make(chan *blockchain.Block, 100)
	r.Register(blockchain.Block{}, r.HandleBlock)
	r.Register(blockchain.Vote{}, r.HandleVote)
	r.Register(pacemaker.TMO{}, r.HandleTmo)
	r.Register(message.Transaction{}, r.handleTxn)
	r.Register(message.Query{}, r.handleQuery)
	r.Register([]*message.Transaction{}, r.handleTxns)
	r.SetHandleTxs(r.handleTxns)
	gob.Register(blockchain.Block{})
	gob.Register(blockchain.Vote{})
	gob.Register(pacemaker.TC{})
	gob.Register(pacemaker.TMO{})

	// process DTTMO
	r.Register(pacemaker.DTTMO{}, r.handleDTTMO)
	gob.Register(pacemaker.DTTMO{})

	// Is there a better way to reduce the number of parameters?
	switch alg {

	case "hotstuff":
		r.Safety = hotstuff.NewHotStuff(r.Node, r.pm, r.Election, r.committedBlocks, r.forkedBlocks, r.pd)
	case "kauri":
		r.Safety = kauri.NewKauri(r.Node, r.pm, r.Election, r.committedBlocks, r.forkedBlocks, r.pd)
	case "crackle":
		r.Safety = crackle.NewCrackle(r.Node, r.pm, r.Election, r.committedBlocks, r.forkedBlocks, r.pd)
	case "tide":
		r.Safety = tide.NewTide(r.Node, r.pm, r.Election, r.committedBlocks, r.forkedBlocks, r.pd)
	}

	// start after 0.1 second, comment this to wait for client
	//go func() {
	//	time.Sleep(time.Second / 10)
	//	r.startSignal()
	//}()

	// 如果r是第一个view的Leader，等待其他所有节点都启动后，自启动
	// 由于他的第一个Leader，会自动出块，从而唤醒其他Leader
	if r.IsLeader(r.ID(), 1) {
		go func() {
			WaitReplicas("start")
			r.startSignal()
			log.Infof("[%v] has waited enough time to start", r.ID())
		}()
	}

	r.thrus = fmt.Sprintf("Algorithm: %v. N: %v. x: %v. Block size: %v. Payload Size: %v. Byz: %v. Request rate: %v tx/(s*node). Duration: %v s.\n", alg, config.GetConfig().N(), config.GetConfig().X, config.GetConfig().BSize, config.GetConfig().PayloadSize, config.GetConfig().Byz, config.Configuration.Benchmark.Throttle, config.GetConfig().Duration)
	//if alg == "kauri" {
	//	r.thrus += fmt.Sprintf("stretch: %v\n", r.Safety.(*kauri.Kauri).Core.GetStretch())
	//}
	// client
	r.thrus += fmt.Sprintf("Request rate: %v tx/(s*node). Batch size: %v. Concurrency: %v.\n\n", config.Configuration.Benchmark.Throttle, config.GetConfig().ReqBatchSize, config.GetConfig().Benchmark.Concurrency)
	// record runtime data pre 100 view
	// only node 1 record to reduce IO
	if r.Node.ID() == "1" {
		r.initRecordWriter(alg)
	}

	return r
}

/* Processors */

func (r *Replica) processCommittedBlock(block *blockchain.Block) {
	now := time.Now()
	for _, txn := range block.Payload {
		delay := now.Sub(txn.Timestamp)
		r.totalDelay += delay
	}
	r.committedNo++
	r.totalCommittedTx += len(block.Payload)
	log.Infof("[%v] the block is committed, No. of transactions: %v, height: %v, slot: %v, current slot: %v, id: %v", r.ID(), len(block.Payload), block.Height, block.Slot, r.pm.GetCurSlot(), block.ID)
	r.recordData(block.Height)

	// exit on max height, for example, 100000
	if block.Height >= config.GetConfig().MaxHeight {
		log.Errorf("[%v] server stop on max height %v!", r.ID(), block.Height)
		os.Exit(0)
	}
}

func (r *Replica) processForkedBlock(block *blockchain.Block) {
	//if block.Proposer == r.ID() {
	//	for _, txn := range block.Payload {
	//		// collect txn back to mem pool
	//		r.pd.CollectTxn(txn)
	//	}
	//}
	log.Infof("[%v] the block is forked, No. of transactions: %v, view: %v, current view: %v, id: %v", r.ID(), len(block.Payload), block.View, r.pm.GetCurView(), block.ID)
}

// ListenCommittedBlocks listens committed blocks and forked blocks from the protocols
func (r *Replica) ListenCommittedBlocks() {
	for {
		select {
		case committedBlock := <-r.committedBlocks:
			r.processCommittedBlock(committedBlock)
		case forkedBlock := <-r.forkedBlocks:
			r.processForkedBlock(forkedBlock)
		}
	}
}

func (r *Replica) startSignal() {
	if !r.isStarted.Load() {
		r.startTime = time.Now()
		r.lastTime = time.Now()
		log.Debugf("[%v] is boosting", r.ID())
		r.isStarted.Store(true)
		r.start <- true
	}
}

// Start starts event loop
func (r *Replica) Start() {
	go r.Run()
	// wait for the start signal
	<-r.start
	go r.ListenCommittedBlocks()
	for r.isStarted.Load() {
		select {
		case event := <-r.eventChan:
			switch v := event.(type) {
			case blockchain.Block:
				startProcessTime := time.Now()
				r.totalProposeDuration += startProcessTime.Sub(v.Timestamp)
				_ = r.Safety.ProcessBlock(&v)
				r.totalProcessDuration += time.Now().Sub(startProcessTime)
				r.voteStart = time.Now()
				r.processedNo++
			case blockchain.Vote:
				startProcessTime := time.Now()
				r.Safety.ProcessVote(&v)
				processingDuration := time.Now().Sub(startProcessTime)
				r.totalVoteTime += processingDuration
				r.voteNo++
			case pacemaker.TMO:
				r.Safety.ProcessRemoteTmo(&v)
			default:
				log.Errorf("[%v] unknown event: %v", r.ID(), event)
			}
		case slot := <-r.pm.Timer.TimeoutChan():
			r.Safety.ProcessLocalTmo(slot)
		case event := <-r.pm.EventManager.TimeoutChan():
			r.Safety.ProcessEventTmo(event)
		}

	}
}
