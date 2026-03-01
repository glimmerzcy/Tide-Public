package tide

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
	"github.com/glimmerzcy/tide/tools/log"
)

type Tide struct {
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

func NewTide(
	node node.Node,
	pm *pacemaker.Pacemaker,
	elec election.Election,
	committedBlocks chan *blockchain.Block,
	forkedBlocks chan *blockchain.Block,
	pd *mempool.Producer) *Tide {

	td := new(Tide)
	td.Node = node
	td.Election = elec
	td.pm = pm
	td.committedBlocks = committedBlocks
	td.forkedBlocks = forkedBlocks
	td.pd = pd
	// set n to 1, QC的构建不是在bc里判断的
	td.bc = blockchain.NewBlockchain(1)
	td.bufferedBlocks = make(map[crypto.Identifier][]*blockchain.Block)
	td.bufferedQCs = make(map[crypto.Identifier]*blockchain.QC)

	td.Core = NewCore(config.GetConfig().N(), config.GetConfig().R, config.GetConfig().K, config.GetConfig().A, td.ID().Node(), elec)

	td.latestQC = blockchain.ZeroQC
	td.lastBlock = blockchain.GenesisBlock
	td.bc.AddBlock(td.lastBlock)
	td.processCertificate(td.lastBlock.QC)

	return td
}

func (td *Tide) processBufferedBlock(block *blockchain.Block) {
	blocks, ok := td.bufferedBlocks[block.ID]
	if ok {
		delete(td.bufferedBlocks, block.ID)
		for _, b := range blocks {
			_ = td.ProcessBlock(b)
		}
	}
}

func (td *Tide) bufferBlock(block *blockchain.Block) {
	blocks, ok := td.bufferedBlocks[block.PrevID]
	if !ok {
		blocks = make([]*blockchain.Block, 0)
	}
	blocks = append(blocks, block)
	td.bufferedBlocks[block.PrevID] = blocks
}

func (td *Tide) ProcessBlock(block *blockchain.Block) error {
	log.Debugf("[%v] is processing block from %v, block slot: %v, id: %v, vertexID: %v", td.ID(), block.Proposer.Node(), block.Slot, block.ID, block.VertexID)

	// reply to asking missing block
	if block.View == -1 {
		missingBlock, err := td.bc.GetBlockByID(block.ID)
		if err != nil {
			return err
		}
		// CORE reply to missing block, set vertexID
		missingBlock.VertexID = block.VertexID
		missingBlock.Proposer = td.ID()

		td.Send(block.Proposer, missingBlock)
		log.Debugf("[%v] send missing block %v to %v", td.ID(), missingBlock.ID, block.Proposer)
		return nil
	}

	if td.bc.Exists(block.ID) {
		log.Debugf("[%v] received a redundant block, block id: %v", td.ID(), block.ID)
		return nil
	}

	if !td.Election.IsLeader(block.Proposer, block.View) {
		return fmt.Errorf("received a proposal (%v) from an invalid leader (%v)", block.View, block.Proposer)
	}

	if !td.bc.Exists(block.PrevID) {
		// ask missing block from leader
		// performance reduce a little, less than 5% with 16 nodes
		td.Send(block.Proposer, &blockchain.Block{
			Slot:     types.Slot{View: -1, Seq: -1},
			Proposer: td.ID(),
			ID:       block.PrevID,
			// CORE ask for missing block, the vertexID should be same
			VertexID: block.VertexID,
		})

		td.bufferBlock(block)
		log.Debugf("[%v] the block is buffered, block view: %v", td.ID(), block.View)
		return nil
	}

	// If the block is not proposed by itself, then verify.
	if block.Proposer != td.ID() {
		blockIsVerified, _ := crypto.PubVerify(block.Sig, crypto.IDToByte(block.ID), block.Proposer)
		if !blockIsVerified {
			log.Warningf("[%v] received a block with an invalid signature, blockID: %v, proposer: %v", td.ID(), block.ID, block.Proposer)
			return fmt.Errorf("[%v] received a block with an invalid signature", td.ID())
		}
		td.pd.GeneratePayload()
	}

	if block.Slot.After(td.lastBlock.Slot) {
		td.lastBlock = block
	}

	td.bc.AddBlock(block)
	td.processCertificate(block.QC)

	// process buffered QC
	qc, ok := td.bufferedQCs[block.ID]
	if ok {
		delete(td.bufferedQCs, block.ID)
		td.processCertificate(qc)
	}

	// sendBlock2Succ may change block.vertexID
	blockVertexID := block.VertexID
	td.sendBlock2Succ(block)
	block.VertexID = blockVertexID

	shouldVote := td.votingRule(block)

	if shouldVote {
		vote := blockchain.MakeVote(block.Slot, td.ID(), block.ID)
		log.Debugf("[%v] sign vote for block, slot: %v, id: %v", td.ID(), block.Slot, block.ID)

		td.ProcessVote(vote)
		td.sendVote2Pred(block)
	} else {
		log.Warningf("[%v] will not vote for block %v %v", td.ID(), block.ID, block.Slot)
	}

	td.processBufferedBlock(block)
	return nil
}

// ProcessVote is actually ProcessVotes
func (td *Tide) ProcessVote(vote *blockchain.Vote) {
	log.Debugf("[%v] is processing the vote, block view: %v, vote map: %v, voter %v", td.ID(), vote.View, vote.AggVoteMap.Votes, vote.Voter)

	if vote.Voter != td.ID() {
		if !vote.Verify() {
			log.Errorf("[%v] received a vote with invalid signature. vote id: %v, vote map: %v, voter: %v", td.ID(), vote.BlockID, vote.AggVoteMap.Votes, vote.Voter)
			return
		}
	}

	vote.AggVoteMap.DeleteOutdatedSig(td.latestQC.Slot)

	td.bufferAVM(vote)

	if !td.IsLeader(td.ID(), vote.View) {
		return
	}

	// leader try to build QC
	slot, sig := td.tryBuildQC(vote)
	// 构建成功
	if slot.Equal(types.ZeroSlot) {
		log.Debugf("[%v] not sufficient votes to build a QC, block id: %v", td.ID(), vote.BlockID)
	} else {
		qc := &blockchain.QC{
			Leader:  td.ID(),
			Slot:    slot,
			BlockID: sig.BlockID,
			BLSSig:  sig,
		}
		log.Debugf("[%v] received enough votes to build a QC, block id: %v, slot: %v", td.ID(), vote.BlockID, qc.Slot)
		td.processCertificate(qc)
	}

	td.pendingBlock(vote)
}

func (td *Tide) pendingBlock(vote *blockchain.Vote) {

	if td.ID() == vote.Voter {
		log.Debugf("self vote")
		return
	}

	_, ok := vote.AggVoteMap.Votes[td.lastBlock.Slot]
	if !ok {
		log.Debugf("[%v] no lastblock vote, slot: %v", td.ID(), td.lastBlock.Slot)
		return
	}

	slot := td.lastBlock.Slot.NextSeq()
	if slot.IsViewFinished() {
		td.viewChange(slot.NextView())
		return
	}
	log.Debugf("[%v] make proposal for pending block, slot: %v", td.ID(), slot)
	td.makeProposal(slot)
}

func (td *Tide) ProcessRemoteTmo(tmo *pacemaker.TMO) {
	log.Debugf("[%v] is processing tmo from %v", td.ID(), tmo.NodeID)
	td.processCertificate(tmo.HighQC)
	// last leader has finished view
	if td.IsLeader(tmo.NodeID, tmo.View-1) {
		td.viewChange(types.Slot{View: tmo.View})
		return
	}
	isBuilt, tc := td.pm.ProcessRemoteTmo(tmo)
	if !isBuilt {
		return
	}
	log.Debugf("[%v] a tc is built for view %v", td.ID(), tc.View)
	td.viewChange(types.Slot{View: tc.View})

}

func (td *Tide) advanceSlot(slot types.Slot) {
	if !slot.After(td.pm.GetCurSlot()) {
		return
	}
	if slot.IsViewFinished() {
		td.viewChange(slot.NextView())
		return
	}
	log.Debugf("[%v] advance to slot: %v", td.ID(), slot)

	td.pm.AdvanceSlot(slot)

	if !td.IsLeader(td.ID(), slot.View) {
		return
	}

	// make proposal for first seq
	if slot.Seq == 0 {
		// drop uncertificated block in previous view
		block, _ := td.bc.GetBlockByID(td.latestQC.BlockID)
		td.lastBlock = block

		td.makeProposal(slot)
	}
}

func (td *Tide) makeProposal(slot types.Slot) {
	qc := td.GetHighQC()
	block := blockchain.MakeBlock(slot, qc, td.lastBlock, td.pd.GeneratePayload(), td.ID())
	// CORE process block by root, vertexID should be 0
	block.VertexID = 0

	log.Debugf("[%v] proposal block for slot: %v, height %v, qc: %v", td.ID(), slot, block.Height, qc.Slot)
	_ = td.ProcessBlock(block)
}

func (td *Tide) viewChange(slot types.Slot) {
	if slot.View <= td.pm.GetCurView() {
		return
	}
	log.Debugf("[%v] view change for view: %v", td.ID(), slot.View)

	tmo := &pacemaker.TMO{
		View:   slot.View,
		NodeID: td.ID(),
		HighQC: td.GetHighQC(),
	}
	td.Broadcast(tmo)
	td.advanceSlot(slot)
}

func (td *Tide) ProcessLocalTmo(slot types.Slot) {
	curSlot := td.pm.GetCurSlot()
	if slot.Before(curSlot) {
		return
	}
	log.Debugf("[%v] process local timeour for slot: %v", td.ID(), slot)

	td.viewChange(slot.NextView())
}

func (td *Tide) GetHighQC() *blockchain.QC {
	return td.latestQC
}

func (td *Tide) GetChainStatus() string {
	chainGrowthRate := td.bc.GetChainGrowth()
	blockIntervals := td.bc.GetBlockIntervals()
	res := fmt.Sprintf("[%v] The current view is: %v, chain growth rate is: %v, ave block interval is: %v", td.ID(), td.pm.GetCurView(), chainGrowthRate, blockIntervals)
	return res
}

// the block proposed first must first aggregate qc,
// because all nodes will vote for it first
func (td *Tide) processCertificate(qc *blockchain.QC) {
	log.Debugf("[%v] is processing a QC, slot: %v, block id: %v", td.ID(), qc.Slot, qc.BlockID)

	if !qc.Slot.After(td.latestQC.Slot) {
		log.Debugf("[%v] QC slot %v <= high qc slot %v", td.ID(), qc.Slot, td.latestQC.Slot)
		return
	}
	if qc.Leader != td.ID() {
		if !qc.Verify() {
			log.Warningf("[%v] received a quorum with invalid signatures", td.ID())
			return
		}
	}

	if !td.bc.Exists(qc.BlockID) {
		td.bufferedQCs[qc.BlockID] = qc
		log.Debugf("[%v] a qc is buffered, slot: %v, id: %v", td.ID(), qc.Slot, qc.BlockID)
		return
	}

	td.updateQC(qc)
	td.advanceSlot(qc.Slot.NextSeq())
}

func (td *Tide) votingRule(block *blockchain.Block) bool {
	return block.QC.Slot.After(td.latestQC.Slot) || td.bc.IsAncestor(td.lockedQC.BlockID, block)

}

func (td *Tide) updateQC(qc *blockchain.QC) {
	if qc.Slot.After(td.latestQC.Slot) {
		td.latestQC = qc
		//	CORE 删除比highQC 小的所有投票
		for view, avm := range td.bufferedAVM {
			if view < td.latestQC.View {
				td.cleanBufferedAVM(view)
			} else {
				avm.DeleteOutdatedSig(td.latestQC.Slot)
			}
		}
	} else {
		return
	}

	block1, err := td.bc.GetBlockByID(td.latestQC.BlockID)
	if err != nil {
		return
	}
	if td.latestQC.View == block1.QC.View {
		td.lockedQC = block1.QC
	} else {
		return
	}

	block2, err := td.bc.GetBlockByID(td.lockedQC.BlockID)
	if err != nil {
		return
	}
	if td.lockedQC.View == block2.QC.View {
		td.committedQC = block2.QC
	} else {
		return
	}

	block3, err := td.bc.GetBlockByID(td.committedQC.BlockID)
	if err != nil {
		return
	}

	log.Debugf("[%v] commit block %v in slot: %v", td.ID(), block3.Slot, td.pm.GetCurSlot())

	// forked blocks are found when pruning
	committedBlocks, forkedBlocks, err := td.bc.CommitBlock(block3.ID, td.pm.GetCurView())
	if err != nil {
		log.Errorf("[%v] cannot commit blocks, %v", td.ID(), err)
		return
	}
	for i := len(committedBlocks) - 1; i >= 0; i-- {
		td.committedBlocks <- committedBlocks[i]
	}
	for _, fBlock := range forkedBlocks {
		td.forkedBlocks <- fBlock
	}
}

func (td *Tide) ProcessEventTmo(event pacemaker.Event) {
	panic("implement me")
}
