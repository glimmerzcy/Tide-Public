package replica

import (
	"fmt"
	stdlog "log"
	"os"
	"path/filepath"
	"time"

	"github.com/glimmerzcy/tide/base/config"
	"github.com/glimmerzcy/tide/tools/log"
)

type Stats struct {
	recordWriter *os.File
	statueStr    string

	thrus                string
	lastViewTime         time.Time
	startTime            time.Time
	lastTime             time.Time
	lastHeight           int
	voteStart            time.Time
	totalCreateDuration  time.Duration
	totalProcessDuration time.Duration
	totalProposeDuration time.Duration
	totalDelay           time.Duration
	totalRoundTime       time.Duration
	totalVoteTime        time.Duration
	totalBlockSize       int
	receivedNo           int
	roundNo              int
	voteNo               int
	totalCommittedTx     int
	latencyNo            int
	proposedNo           int
	processedNo          int
	committedNo          int
}

func (r *Replica) initRecordWriter(alg string) {
	if _, err := os.Stat(dataDir); os.IsNotExist(err) {
		err2 := os.MkdirAll(dataDir, os.ModePerm)
		if err2 != nil {
			stdlog.Fatal(err2)
		}
	}
	// algorithm n x bsize payload byz throttle duration
	throttle := config.Configuration.Benchmark.Throttle
	fname := fmt.Sprintf("%v_%v_%v_%v_%v_%v_%v_%v.csv", alg, config.GetConfig().N(), config.GetConfig().X, config.GetConfig().BSize, config.GetConfig().PayloadSize, config.GetConfig().Byz, throttle, config.GetConfig().Duration)
	f, err := os.Create(filepath.Join(dataDir, fname))
	if err != nil {
		stdlog.Fatal(err)
	}
	r.recordWriter = f
	_, _ = r.recordWriter.WriteString(fmt.Sprint("Time(s),Height,TPS,latency(ms),HeightTime(ms),BlockSize,CommittedRate\n"))
}

// record runtime data
func (r *Replica) recordData(curHeight int) {
	log.Infof("[%v] record data, height: %v", r.ID(), curHeight)
	// should not record
	if r.Node.ID() != "1" || curHeight%config.GetConfig().RecordInterval != 0 {
		return
	}

	now := time.Now()
	dt := now.Sub(r.lastTime)
	dHeight := curHeight - r.lastHeight

	t := now.Sub(r.startTime).Seconds()
	tps := float64(r.totalCommittedTx) / dt.Seconds()
	delay := float64(r.totalDelay.Milliseconds()) / float64(r.totalCommittedTx)
	heightTime := float64(dt.Milliseconds()) / float64(dHeight)
	committedRate := float64(r.committedNo) / float64(dHeight)
	aveBlockSize := float64(r.totalCommittedTx) / float64(r.committedNo)

	timeStr := fmt.Sprintf("Time: %.3f s. ", t)
	heightStr := fmt.Sprintf("Height: %v. ", curHeight)
	tpsStr := fmt.Sprintf("Throughput: %.3f txs/s. ", tps)
	delayStr := fmt.Sprintf("Latency: %.3f ms. ", delay)
	heightTimeStr := fmt.Sprintf("HeightTime: %.3f ms. ", heightTime)
	committedRateStr := fmt.Sprintf("CommittedRate: %.3f. ", committedRate)
	aveBlockSizeStr := fmt.Sprintf("aveBlockSize: %.3f. ", aveBlockSize)
	lineStr := "\n"
	chainStatusStr := r.Safety.GetChainStatus()
	r.statueStr = timeStr + heightStr + tpsStr + delayStr + heightTimeStr + aveBlockSizeStr + committedRateStr + lineStr + chainStatusStr + lineStr

	r.lastTime = now
	r.lastHeight = curHeight
	r.totalCommittedTx = 0
	r.committedNo = 0
	r.totalDelay = 0

	//sed -i 's/"total":.*$/"total": 10,/' config.json
	_, _ = r.recordWriter.WriteString(fmt.Sprintf("%v,%v,%v,%v,%v,%v,%v\n", t, curHeight, tps, delay, heightTime, aveBlockSize, committedRate))
}
