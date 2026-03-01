package replica

import (
	"github.com/glimmerzcy/tide/base/blockchain"
	"github.com/glimmerzcy/tide/base/message"
	"github.com/glimmerzcy/tide/base/pacemaker"
	"github.com/glimmerzcy/tide/tools/log"
)

/* Message Handlers */

func (r *Replica) HandleBlock(block blockchain.Block) {
	r.receivedNo++
	r.startSignal()
	log.Debugf("[%v] received a block from %v, view is %v, id: %v, prevID: %v", r.ID(), block.Proposer, block.View, block.ID, block.PrevID)
	r.eventChan <- block
}

func (r *Replica) HandleVote(vote blockchain.Vote) {
	if vote.View < r.pm.GetCurView() {
		return
	}
	r.startSignal()
	log.Debugf("[%v] received a vote from %v, blockID is %v", r.ID(), vote.Voter, vote.BlockID)
	r.eventChan <- vote
}

func (r *Replica) HandleTmo(tmo pacemaker.TMO) {
	if tmo.View < r.pm.GetCurView() {
		return
	}
	log.Debugf("[%v] received a timeout from %v for view %v", r.ID(), tmo.NodeID, tmo.View)
	r.eventChan <- tmo
}

// handleQuery replies a query with the statistics of the node
func (r *Replica) handleQuery(m message.Query) {
	r.thrus += r.statueStr
	m.Reply(message.QueryReply{Info: r.thrus})
}

func (r *Replica) handleTxn(m message.Transaction) {
	r.pd.AddTxn(&m)
	r.startSignal()
	// the first leader kicks off the protocol
	//if r.pm.GetCurView() == 0 && r.IsLeader(r.ID(), 1) {
	//	log.Debugf("[%v] is going to kick off the protocol", r.ID())
	//	r.pm.AdvanceView(0)
	//}
}

func (r *Replica) handleTxns(txs []*message.Transaction) {
	r.startSignal()
	r.pd.AddTxs(txs)
}

func (r *Replica) handleDTTMO(tmo pacemaker.DTTMO) {
	r.eventChan <- tmo
}
