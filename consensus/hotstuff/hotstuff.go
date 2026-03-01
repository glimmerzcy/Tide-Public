package hotstuff

import (
	"fmt"

	"github.com/glimmerzcy/tide/base/blockchain"
	"github.com/glimmerzcy/tide/base/config"
	"github.com/glimmerzcy/tide/base/election"
	"github.com/glimmerzcy/tide/base/mempool"
	"github.com/glimmerzcy/tide/base/node"
	"github.com/glimmerzcy/tide/base/pacemaker"
	"github.com/glimmerzcy/tide/tools/crypto"
	"github.com/glimmerzcy/tide/tools/log"

	"github.com/glimmerzcy/tide/base/types"
)

type HotStuff struct {
	node.Node
	election.Election
	pm              *pacemaker.Pacemaker
	pd              *mempool.Producer
	bc              *blockchain.BlockChain
	committedBlocks chan *blockchain.Block
	forkedBlocks    chan *blockchain.Block
	bufferedQCs     map[crypto.Identifier]*blockchain.QC
	bufferedBlocks  map[crypto.Identifier][]*blockchain.Block

	lastBlock   *blockchain.Block
	latestQC    *blockchain.QC
	lockedQC    *blockchain.QC
	committedQC *blockchain.QC
}

func NewHotStuff(
	node node.Node,
	pm *pacemaker.Pacemaker,
	elec election.Election,
	committedBlocks chan *blockchain.Block,
	forkedBlocks chan *blockchain.Block,
	pd *mempool.Producer) *HotStuff {
	hs := new(HotStuff)
	hs.Node = node
	hs.Election = elec
	hs.pm = pm
	hs.pd = pd
	hs.bc = blockchain.NewBlockchain(config.GetConfig().N())
	hs.bufferedBlocks = make(map[crypto.Identifier][]*blockchain.Block)
	hs.bufferedQCs = make(map[crypto.Identifier]*blockchain.QC)
	hs.committedBlocks = committedBlocks
	hs.forkedBlocks = forkedBlocks

	hs.latestQC = blockchain.ZeroQC
	hs.lastBlock = blockchain.GenesisBlock
	hs.bc.AddBlock(hs.lastBlock)
	hs.processCertificate(hs.lastBlock.QC)

	return hs
}

func (hs *HotStuff) processBufferedBlock(block *blockchain.Block) {
	blocks, ok := hs.bufferedBlocks[block.ID]
	if ok {
		delete(hs.bufferedBlocks, block.ID)
		for _, b := range blocks {
			_ = hs.ProcessBlock(b)
		}
	}
}

func (hs *HotStuff) bufferBlock(block *blockchain.Block) {
	blocks, ok := hs.bufferedBlocks[block.PrevID]
	if !ok {
		blocks = make([]*blockchain.Block, 0)
	}
	blocks = append(blocks, block)
	hs.bufferedBlocks[block.PrevID] = blocks
}

func (hs *HotStuff) ProcessBlock(block *blockchain.Block) error {
	log.Debugf("[%v] is processing block from %v, slot: %v, id: %v", hs.ID(), block.Proposer.Node(), block.Slot, block.ID)
	if hs.bc.Exists(block.ID) {
		log.Debugf("[%v] received a redundant block, slot: %v", block.Slot)
		return nil
	}

	if !hs.Election.IsLeader(block.Proposer, block.View) {
		return fmt.Errorf("received a proposal (%v) from an invalid leader (%v)", block.View, block.Proposer)
	}

	if !hs.bc.Exists(block.PrevID) {
		hs.bufferBlock(block)
		log.Debugf("[%v] the block is buffered, block slot: %v", hs.ID(), block.Slot)
		return nil
	}

	if block.Proposer != hs.ID() {
		blockIsVerified, _ := crypto.PubVerify(block.Sig, crypto.IDToByte(block.ID), block.Proposer)
		if !blockIsVerified {
			log.Warningf("[%v] received a block with an invalid signature", hs.ID())
			return fmt.Errorf("[%v] received a block with an invalid signature", hs.ID())
		}
		hs.pd.GeneratePayload()
	}

	if block.Slot.After(hs.lastBlock.Slot) {
		hs.lastBlock = block
	}
	hs.bc.AddBlock(block)
	hs.processCertificate(block.QC)

	// process buffered QC
	qc, ok := hs.bufferedQCs[block.ID]
	if ok {
		delete(hs.bufferedQCs, block.ID)
		hs.processCertificate(qc)
	}

	shouldVote := hs.votingRule(block)
	if shouldVote {
		vote := blockchain.MakeVote(block.Slot, hs.ID(), block.ID)
		// vote is sent to current leader
		voteAggregator := hs.FindLeaderFor(block.View)
		if voteAggregator == hs.ID() {
			log.Debugf("[%v] vote is sent to itself, id: %v", hs.ID(), vote.BlockID)
			hs.ProcessVote(vote)
		} else {
			log.Debugf("[%v] vote is sent to %v, id: %v", hs.ID(), voteAggregator, vote.BlockID)
			hs.Send(voteAggregator, vote)
		}
	} else {
		log.Errorf("[%v] is not going to vote for block, id: %v", hs.ID(), block.ID)
	}

	hs.processBufferedBlock(block)
	return nil
}

func (hs *HotStuff) ProcessVote(vote *blockchain.Vote) {
	log.Debugf("[%v] is processing the vote, block id: %v", hs.ID(), vote.BlockID)
	if vote.Voter != hs.ID() {
		voteIsVerified := vote.Verify()
		if !voteIsVerified {
			log.Warningf("[%v] received a vote with invalid signature. vote id: %v", hs.ID(), vote.BlockID)
			return
		}
	}
	isBuilt, qc := hs.bc.AddVote(vote)
	if !isBuilt {
		log.Debugf("[%v] not sufficient votes to build a QC, block id: %v", hs.ID(), vote.BlockID)
		return
	}
	log.Debugf("[%v] received enought votes to build a QC, block id: %v, slot: %v", hs.ID(), vote.BlockID, qc.Slot)
	qc.Leader = hs.ID()
	// buffer the QC if the block has not been received
	_, err := hs.bc.GetBlockByID(qc.BlockID)
	if err != nil {
		hs.bufferedQCs[qc.BlockID] = qc
		return
	}
	hs.processCertificate(qc)
}

func (hs *HotStuff) ProcessRemoteTmo(tmo *pacemaker.TMO) {
	log.Debugf("[%v] is processing tmo from %v", hs.ID(), tmo.NodeID)
	hs.processCertificate(tmo.HighQC)
	// last leader has finished view
	if hs.IsLeader(tmo.NodeID, tmo.View-1) {
		hs.viewChange(types.Slot{View: tmo.View})
		return
	}
	isBuilt, tc := hs.pm.ProcessRemoteTmo(tmo)
	if !isBuilt {
		return
	}
	log.Debugf("[%v] a tc is built for view %v", hs.ID(), tc.View)
	hs.viewChange(types.Slot{View: tc.View})
}

func (hs *HotStuff) advanceSlot(slot types.Slot) {
	if !slot.After(hs.pm.GetCurSlot()) {
		return
	}
	if slot.IsViewFinished() {
		hs.viewChange(slot.NextView())
		return
	}
	log.Debugf("[%v] advance to slot: %v", hs.ID(), slot)

	hs.pm.AdvanceSlot(slot)
	//	MakeProposal
	if hs.Election.IsLeader(hs.ID(), slot.View) {

		if slot.Seq == 0 {
			// drop uncertificated block in previous view
			block, _ := hs.bc.GetBlockByID(hs.latestQC.BlockID)
			hs.lastBlock = block
		}

		qc := hs.GetHighQC()
		block := blockchain.MakeBlock(slot, qc, hs.lastBlock, hs.pd.GeneratePayload(), hs.ID())
		log.Debugf("[%v] proposal block for slot: %v, height %v, qc: %v", hs.ID(), slot, block.Height, qc.Slot)
		_ = hs.ProcessBlock(block)
		hs.Broadcast(block)
	}
}

func (hs *HotStuff) viewChange(slot types.Slot) {
	if slot.View <= hs.pm.GetCurView() {
		return
	}
	log.Debugf("[%v] view change for view: %v", hs.ID(), slot.View)

	tmo := &pacemaker.TMO{
		View:   slot.View,
		NodeID: hs.ID(),
		HighQC: hs.GetHighQC(),
	}
	hs.Broadcast(tmo)
	hs.advanceSlot(slot)
}

func (hs *HotStuff) ProcessLocalTmo(slot types.Slot) {
	curSlot := hs.pm.GetCurSlot()
	if slot.Before(curSlot) {
		return
	}
	log.Debugf("[%v] process local timeour for slot: %v", hs.ID(), slot)

	hs.viewChange(slot.NextView())
}

func (hs *HotStuff) GetHighQC() *blockchain.QC {
	return hs.latestQC
}

func (hs *HotStuff) GetChainStatus() string {
	chainGrowthRate := hs.bc.GetChainGrowth()
	blockIntervals := hs.bc.GetBlockIntervals()
	return fmt.Sprintf("[%v] The current slot is: %v, chain growth rate is: %v, block interval is: %v", hs.ID(), hs.pm.GetCurSlot(), chainGrowthRate, blockIntervals)
}

func (hs *HotStuff) processCertificate(qc *blockchain.QC) {
	log.Debugf("[%v] is processing a QC, slot: %v", hs.ID(), qc.Slot)

	if !qc.Slot.After(hs.latestQC.Slot) {
		log.Debugf("[%v] QC slot %v <= high qc slot %v", hs.ID(), qc.Slot, hs.latestQC.Slot)
		return
	}
	if qc.Leader != hs.ID() {
		quorumIsVerified := qc.Verify()
		if quorumIsVerified == false {
			log.Errorf("[%v] received a quorum with invalid signatures", hs.ID())
			return
		}
	}

	if !hs.bc.Exists(qc.BlockID) {
		hs.bufferedQCs[qc.BlockID] = qc
		log.Debugf("[%v] a qc is buffered, slot: %v, id: %v", hs.ID(), qc.Slot, qc.BlockID)
		return
	}

	hs.updateQC(qc)
	hs.advanceSlot(qc.Slot.NextSeq())
}

func (hs *HotStuff) votingRule(block *blockchain.Block) bool {
	return block.QC.Slot.After(hs.latestQC.Slot) || hs.bc.IsAncestor(hs.lockedQC.BlockID, block)
}

func (hs *HotStuff) updateQC(qc *blockchain.QC) {
	if qc.Slot.After(hs.latestQC.Slot) {
		hs.latestQC = qc
	} else {
		return
	}

	block1, err := hs.bc.GetBlockByID(hs.latestQC.BlockID)
	if err != nil {
		return
	}
	if block1.PrevID == block1.QC.BlockID {
		hs.lockedQC = block1.QC
	} else {
		return
	}

	block2, err := hs.bc.GetBlockByID(hs.lockedQC.BlockID)
	if err != nil {
		return
	}
	if block2.PrevID == block2.QC.BlockID {
		hs.committedQC = block2.QC
	} else {
		return
	}

	block3, err := hs.bc.GetBlockByID(hs.committedQC.BlockID)
	if err != nil {
		return
	}

	log.Debugf("[%v] commit block %v in slot: %v", hs.ID(), block3.Slot, hs.pm.GetCurSlot())

	// forked blocks are found when pruning
	committedBlocks, forkedBlocks, err := hs.bc.CommitBlock(block3.ID, hs.pm.GetCurView())
	if err != nil {
		log.Errorf("[%v] cannot commit blocks, %w", hs.ID(), err)
		return
	}
	for i := len(committedBlocks) - 1; i >= 0; i-- {
		hs.committedBlocks <- committedBlocks[i]
	}
	for _, fBlock := range forkedBlocks {
		hs.forkedBlocks <- fBlock
	}
}

func (hs *HotStuff) ProcessEventTmo(event pacemaker.Event) {
	//TODO implement me
	panic("implement me")
}
