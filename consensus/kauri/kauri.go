package kauri

import (
	"fmt"

	"github.com/glimmerzcy/tide/base/blockchain"
	"github.com/glimmerzcy/tide/base/config"
	"github.com/glimmerzcy/tide/base/election"
	"github.com/glimmerzcy/tide/base/mempool"
	"github.com/glimmerzcy/tide/base/node"
	"github.com/glimmerzcy/tide/base/pacemaker"
	"github.com/glimmerzcy/tide/base/types"
	"github.com/glimmerzcy/tide/tools/crypto"
	"github.com/glimmerzcy/tide/tools/identity"
	"github.com/glimmerzcy/tide/tools/log"
)

type Kauri struct {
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

	*Core
}

func NewKauri(
	node node.Node,
	pm *pacemaker.Pacemaker,
	elec election.Election,
	committedBlocks chan *blockchain.Block,
	forkedBlocks chan *blockchain.Block,
	pd *mempool.Producer) *Kauri {

	ka := new(Kauri)
	ka.Node = node
	ka.Election = elec
	ka.pm = pm
	ka.committedBlocks = committedBlocks
	ka.forkedBlocks = forkedBlocks
	ka.pd = pd
	ka.bc = blockchain.NewBlockchain(config.GetConfig().N())
	ka.bufferedBlocks = make(map[crypto.Identifier][]*blockchain.Block)
	ka.bufferedQCs = make(map[crypto.Identifier]*blockchain.QC)

	ka.Core = NewCore(config.GetConfig().N(), config.GetConfig().X, ka.ID().Node(), elec)

	ka.latestQC = blockchain.ZeroQC
	ka.lastBlock = blockchain.GenesisBlock
	ka.bc.AddBlock(ka.lastBlock)
	ka.processCertificate(ka.lastBlock.QC)

	return ka
}

func (ka *Kauri) processBufferedBlock(block *blockchain.Block) {
	blocks, ok := ka.bufferedBlocks[block.ID]
	if ok {
		delete(ka.bufferedBlocks, block.ID)
		for _, b := range blocks {
			_ = ka.ProcessBlock(b)
		}
	}
}

func (ka *Kauri) bufferBlock(block *blockchain.Block) {
	blocks, ok := ka.bufferedBlocks[block.PrevID]
	if !ok {
		blocks = make([]*blockchain.Block, 0)
	}
	blocks = append(blocks, block)
	ka.bufferedBlocks[block.PrevID] = blocks
}

func (ka *Kauri) ProcessBlock(block *blockchain.Block) error {
	log.Debugf("[%v] is processing block from %v, block slot: %v, id: %v", ka.ID(), block.Proposer.Node(), block.Slot, block.ID)

	// reply to asking missing block
	if block.View == -1 {
		missingBlock, err := ka.bc.GetBlockByID(block.ID)
		if err != nil {
			return err
		}
		ka.Send(block.Proposer, missingBlock)
		log.Debugf("[%v] send missing block %v to %v", ka.ID(), missingBlock.ID, block.Proposer)
		return nil
	}

	if ka.bc.Exists(block.ID) {
		log.Debugf("[%v] received a redundant block, block id: %v", ka.ID(), block.ID)
		return nil
	}

	if !ka.Election.IsLeader(block.Proposer, block.View) {
		return fmt.Errorf("received a proposal (%v) from an invalid leader (%v)", block.View, block.Proposer)
	}

	if !ka.bc.Exists(block.PrevID) {
		// ask missing block from leader
		ka.Send(ka.FindLeaderFor(block.View), &blockchain.Block{
			Slot:     types.Slot{View: -1},
			Proposer: ka.ID(),
			ID:       block.PrevID,
		})

		ka.bufferBlock(block)
		log.Debugf("[%v] the block is buffered, block view: %v", ka.ID(), block.View)
		return nil
	}

	// If the block is not proposed by itself, then verify.
	if block.Proposer != ka.ID() {
		blockIsVerified, _ := crypto.PubVerify(block.Sig, crypto.IDToByte(block.ID), block.Proposer)
		if !blockIsVerified {
			log.Warningf("[%v] received a block with an invalid signature", ka.ID())
			return fmt.Errorf("[%v] received a block with an invalid signature", ka.ID())
		}
		ka.pd.GeneratePayload()
	}

	if block.Slot.After(ka.lastBlock.Slot) {
		ka.lastBlock = block
	}

	ka.bc.AddBlock(block)
	ka.processCertificate(block.QC)

	// process buffered QC
	qc, ok := ka.bufferedQCs[block.ID]
	if ok {
		delete(ka.bufferedQCs, block.ID)
		ka.processCertificate(qc)
	}

	ka.ProcessBlockInTree(block)

	shouldVote := ka.votingRule(block)
	if shouldVote {
		vote := blockchain.MakeVote(block.Slot, ka.ID(), block.ID)
		ka.ProcessVote(vote)
	}

	// CORE spread block redundantly
	for i := 1; i <= 2; i++ {
		ka.Send(identity.NewNodeID(((ka.id+i-1)%ka.n)+1), block)
	}

	ka.processBufferedBlock(block)
	return nil
}

// ProcessVote is actually ProcessVotes
func (ka *Kauri) ProcessVote(vote *blockchain.Vote) {
	log.Debugf("[%v] is processing the vote for slot: %v, signers: %v", ka.ID(), vote.Slot, vote.AggVoteMap)

	if vote.Voter != ka.ID() {
		if !vote.Verify() {
			log.Warningf("[%v] received a vote with invalid signature. vote id: %v", ka.ID(), vote.BlockID)
			return
		}
	}

	ka.bufferVotes(vote)

	if !ka.IsLeader(ka.ID(), vote.View) {
		// CORE check if enough votes to send back to father
		if ka.isReceivedEnough(vote) {
			ka.SendVote2Father(vote.BlockID)
		}
		return
	}

	// CORE root handle the final votes, as normal
	isBuile, sig := ka.tryBuildQC(vote)
	if !isBuile {
		log.Debugf("[%v] not sufficient votes to build a QC, block id: %v", ka.ID(), vote.BlockID)
		return
	}

	qc := &blockchain.QC{
		Leader:  ka.ID(),
		Slot:    vote.Slot,
		BlockID: vote.BlockID,
		BLSSig:  sig,
	}
	log.Debugf("[%v] received enough votes to build a QC, block id: %v, slot: %v", ka.ID(), vote.BlockID, qc.Slot)
	ka.processCertificate(qc)
}

func (ka *Kauri) ProcessRemoteTmo(tmo *pacemaker.TMO) {
	log.Debugf("[%v] is processing tmo from %v", ka.ID(), tmo.NodeID)
	ka.processCertificate(tmo.HighQC)
	// last leader has finished view
	if ka.IsLeader(tmo.NodeID, tmo.View-1) {
		ka.viewChange(types.Slot{View: tmo.View})
		return
	}
	isBuilt, tc := ka.pm.ProcessRemoteTmo(tmo)
	if !isBuilt {
		return
	}
	log.Debugf("[%v] a tc is built for view %v", ka.ID(), tc.View)
	ka.viewChange(types.Slot{View: tc.View})
}

func (ka *Kauri) advanceSlot(slot types.Slot) {
	if !slot.After(ka.pm.GetCurSlot()) {
		return
	}
	if slot.IsViewFinished() {
		ka.viewChange(slot.NextView())
		return
	}
	log.Debugf("[%v] advance to slot: %v", ka.ID(), slot)

	ka.pm.AdvanceSlot(slot)
	//	MakeProposal for stretch
	if ka.Election.IsLeader(ka.ID(), slot.View) {
		log.Debugf("[%v] make proposal in view %v, stretch from seq %v to %v", ka.ID(), slot.View, ka.nextProposalSeq, slot.Seq+ka.stretch-1)

		if slot.Seq == 0 {
			// drop uncertificated block in previous view
			block, _ := ka.bc.GetBlockByID(ka.latestQC.BlockID)
			ka.lastBlock = block
		}

		for ka.nextProposalSeq < slot.Seq+ka.stretch {
			qc := ka.GetHighQC()
			proposalSlot := types.Slot{
				View: slot.View,
				Seq:  ka.nextProposalSeq,
			}
			block := blockchain.MakeBlock(proposalSlot, qc, ka.lastBlock, ka.pd.GeneratePayload(), ka.ID())
			log.Debugf("[%v] proposal block for slot: %v, height %v, qc: %v", ka.ID(), proposalSlot, block.Height, qc.Slot)
			_ = ka.ProcessBlock(block)
			ka.nextProposalSeq++
		}
	}
}

func (ka *Kauri) viewChange(slot types.Slot) {
	if slot.View <= ka.pm.GetCurView() {
		return
	}
	log.Debugf("[%v] view change for view: %v", ka.ID(), slot.View)

	tmo := &pacemaker.TMO{
		View:   slot.View,
		NodeID: ka.ID(),
		HighQC: ka.GetHighQC(),
	}
	ka.Broadcast(tmo)
	ka.nextProposalSeq = 0
	ka.advanceSlot(slot)
}

func (ka *Kauri) ProcessLocalTmo(slot types.Slot) {
	curSlot := ka.pm.GetCurSlot()
	if slot.Before(curSlot) {
		return
	}
	log.Debugf("[%v] process local timeour for slot: %v", ka.ID(), slot)

	ka.viewChange(slot.NextView())
}

func (ka *Kauri) GetHighQC() *blockchain.QC {
	return ka.latestQC
}

func (ka *Kauri) GetChainStatus() string {
	chainGrowthRate := ka.bc.GetChainGrowth()
	blockIntervals := ka.bc.GetBlockIntervals()
	return fmt.Sprintf("[%v] The current slot is: %v, chain growth rate is: %v, block interval is: %v", ka.ID(), ka.pm.GetCurSlot(), chainGrowthRate, blockIntervals)
}

// the block proposed first must first aggregate qc,
// because all nodes will vote for it first
func (ka *Kauri) processCertificate(qc *blockchain.QC) {
	log.Debugf("[%v] is processing a QC, slot: %v, block id: %v", ka.ID(), qc.Slot, qc.BlockID)

	if !qc.Slot.After(ka.latestQC.Slot) {
		log.Debugf("[%v] QC slot %v <= high qc slot %v", ka.ID(), qc.Slot, ka.latestQC.Slot)
		return
	}
	if qc.Leader != ka.ID() {
		if !qc.Verify() {
			log.Warningf("[%v] received a quorum with invalid signatures", ka.ID())
			return
		}
	}

	if !ka.bc.Exists(qc.BlockID) {
		ka.bufferedQCs[qc.BlockID] = qc
		log.Debugf("[%v] a qc is buffered, slot: %v, id: %v", ka.ID(), qc.Slot, qc.BlockID)
		return
	}

	ka.updateQC(qc)
	ka.advanceSlot(qc.Slot.NextSeq())
}

func (ka *Kauri) votingRule(block *blockchain.Block) bool {
	return block.QC.Slot.After(ka.latestQC.Slot) || ka.bc.IsAncestor(ka.lockedQC.BlockID, block)

}

func (ka *Kauri) updateQC(qc *blockchain.QC) {
	if qc.Slot.After(ka.latestQC.Slot) {
		ka.latestQC = qc
	} else {
		return
	}

	block1, err := ka.bc.GetBlockByID(ka.latestQC.BlockID)
	if err != nil {
		return
	}
	if ka.latestQC.View == block1.QC.View {
		ka.lockedQC = block1.QC
	} else {
		return
	}

	block2, err := ka.bc.GetBlockByID(ka.lockedQC.BlockID)
	if err != nil {
		return
	}
	if ka.lockedQC.View == block2.QC.View {
		ka.committedQC = block2.QC
	} else {
		return
	}

	block3, err := ka.bc.GetBlockByID(ka.committedQC.BlockID)
	if err != nil {
		return
	}

	log.Debugf("[%v] commit block %v in slot: %v", ka.ID(), block3.Slot, ka.pm.GetCurSlot())

	// forked blocks are found when pruning
	committedBlocks, forkedBlocks, err := ka.bc.CommitBlock(block3.ID, ka.pm.GetCurView())
	if err != nil {
		log.Errorf("[%v] cannot commit blocks, %w", ka.ID(), err)
		return
	}
	for i := len(committedBlocks) - 1; i >= 0; i-- {
		ka.committedBlocks <- committedBlocks[i]
	}
	for _, fBlock := range forkedBlocks {
		ka.forkedBlocks <- fBlock
	}
}

func (ka *Kauri) ProcessEventTmo(event pacemaker.Event) {
	log.Debugf("[%v] is processing timeout for event: %v", ka.ID(), event.ID)
	ka.SendVote2Father(event.ID)
}
