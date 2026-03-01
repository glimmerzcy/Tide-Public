package crackle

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

type Crackle struct {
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

func NewCrackle(
	node node.Node,
	pm *pacemaker.Pacemaker,
	elec election.Election,
	committedBlocks chan *blockchain.Block,
	forkedBlocks chan *blockchain.Block,
	pd *mempool.Producer) *Crackle {

	c := new(Crackle)
	c.Node = node
	c.Election = elec
	c.pm = pm
	c.pd = pd
	c.bufferedBlocks = make(map[crypto.Identifier][]*blockchain.Block)
	c.bufferedQCs = make(map[crypto.Identifier]*blockchain.QC)
	c.committedBlocks = committedBlocks
	c.forkedBlocks = forkedBlocks
	c.bc = blockchain.NewBlockchain(config.GetConfig().N())

	// n, x, k, id
	c.Core = NewCore(config.GetConfig().N(), config.Configuration.X, c.ID().Node(), elec)

	c.latestQC = blockchain.ZeroQC
	c.lastBlock = blockchain.GenesisBlock
	c.bc.AddBlock(c.lastBlock)
	c.processCertificate(c.lastBlock.QC)

	return c
}

func (c *Crackle) processBufferedBlock(block *blockchain.Block) {
	blocks, ok := c.bufferedBlocks[block.ID]
	if ok {
		delete(c.bufferedBlocks, block.ID)
		for _, b := range blocks {
			_ = c.ProcessBlock(b)
		}
	}
}

func (c *Crackle) bufferBlock(block *blockchain.Block) {
	blocks, ok := c.bufferedBlocks[block.PrevID]
	if !ok {
		blocks = make([]*blockchain.Block, 0)
	}
	blocks = append(blocks, block)
	c.bufferedBlocks[block.PrevID] = blocks
}

func (c *Crackle) ProcessBlock(block *blockchain.Block) error {
	log.Debugf("[%v] is processing block from %v, view: %v, id: %v", c.ID(), block.Proposer.Node(), block.View, block.ID)

	// reply to asking missing block
	if block.View == -1 {
		missingBlock, err := c.bc.GetBlockByID(block.ID)
		if err != nil {
			return err
		}
		c.Send(block.Proposer, missingBlock)
		log.Debugf("[%v] send missing block %v to %v", c.ID(), missingBlock.ID, block.Proposer)
		return nil
	}

	if c.bc.Exists(block.ID) {
		log.Debugf("[%v] received a redundant block, block id: %v", c.ID(), block.ID)
		return nil
	}

	if !c.Election.IsLeader(block.Proposer, block.View) {
		return fmt.Errorf("received a proposal (%v) from an invalid leader (%v)", block.View, block.Proposer)
	}

	if !c.bc.Exists(block.PrevID) {
		// ask missing block from leader
		c.Send(c.FindLeaderFor(block.View), &blockchain.Block{
			Slot:     types.Slot{View: -1},
			Proposer: c.ID(),
			ID:       block.PrevID,
		})

		c.bufferBlock(block)
		log.Debugf("[%v] the block is buffered, block view: %v", c.ID(), block.View)
		return nil
	}

	// If the block is not proposed by itself, then verify.
	if block.Proposer != c.ID() {
		blockIsVerified, _ := crypto.PubVerify(block.Sig, crypto.IDToByte(block.ID), block.Proposer)
		if !blockIsVerified {
			log.Warningf("[%v] received a block with an invalid signature", c.ID())
			return fmt.Errorf("[%v] received a block with an invalid signature", c.ID())
		}
		c.pd.GeneratePayload()
	}

	if block.Slot.After(c.lastBlock.Slot) {
		c.lastBlock = block
	} else {
		log.Debugf("[%v] received a block %v before last block %v", c.ID(), block.Slot, c.lastBlock.Slot)
	}
	c.bc.AddBlock(block)
	c.processCertificate(block.QC)

	c.bufferedBlockID[block.Slot] = block.ID

	// process buffered QC
	qc, ok := c.bufferedQCs[block.ID]
	if ok {
		delete(c.bufferedQCs, block.ID)
		c.processCertificate(qc)
	}

	if c.IsLeader(c.ID(), block.View) {
		committee := c.getCommittee(block.Slot)
		// CORE spread block to sampling node
		log.Debugf("[%v] spread block %v to children %v", c.ID(), block.ID, committee.children)
		log.Debugf("[%v] treeNode for slot %v, heith %v, father %v, children %v", c.ID(), block.Slot, committee.height, committee.father, committee.children)
		c.Sends(committee.children, block)
	}

	treeNode := c.getTreeNode(block.Slot)
	// CORE interNode in tree to vote
	if treeNode.height == 2 {
		shouldVote := c.votingRule(block)
		if shouldVote {
			vote := blockchain.MakeVote(block.Slot, c.ID(), block.ID)
			// vote is sent to the next leader
			voteAggregator := c.FindLeaderFor(block.View)
			if voteAggregator == c.ID() {
				log.Debugf("[%v] vote is sent to itself, id: %v", c.ID(), vote.BlockID)
				c.ProcessVote(vote)
			} else {
				log.Debugf("[%v] vote is sent to %v, id: %v", c.ID(), voteAggregator, vote.BlockID)
				c.Send(voteAggregator, vote)
			}
		} else {
			log.Warningf("[%v] will not vote for block %v %v", c.ID(), block.ID, block.Slot)
			log.Warningf("[%v] will not vote for block %v %v, bool: %v %v, lockedQC: %v", c.ID(), block.ID, block.Slot, block.QC.Slot.After(c.latestQC.Slot), c.bc.IsAncestor(c.lockedQC.BlockID, block), c.lockedQC)

		}
	}

	// CORE spread block to others, those aren't sampling node
	log.Debugf("[%v] spread block %v to children %v", c.ID(), block.ID, treeNode.children)
	log.Debugf("[%v] treeNode for slot %v, heith %v, father %v, children %v", c.ID(), block.Slot, treeNode.height, treeNode.father, treeNode.children)
	c.Sends(treeNode.children, block)

	c.processBufferedBlock(block)
	return nil
}

func (c *Crackle) ProcessVote(vote *blockchain.Vote) {
	curSlot := c.pm.GetCurSlot()
	// vote is out of date
	if vote.View < curSlot.View || (curSlot.Seq-vote.Seq) >= c.k {
		return
	}

	log.Debugf("[%v] is processing the vote, block id: %v", c.ID(), vote.BlockID)
	if vote.Voter != c.ID() {
		if !vote.Verify() {
			log.Warningf("[%v] received a vote with invalid signature. vote id: %v", c.ID(), vote.BlockID)
			return
		}
	}

	c.bufferAVM(vote)

	// must be a leader, try to build qc
	if c.tryBuildQC(curSlot) {
		c.FinishSlot(curSlot)
	}
}

func (c *Crackle) ProcessRemoteTmo(tmo *pacemaker.TMO) {
	log.Debugf("[%v] is processing tmo from %v", c.ID(), tmo.NodeID)
	c.processCertificate(tmo.HighQC)
	// last leader has finished view
	if c.IsLeader(tmo.NodeID, tmo.View-1) {
		c.viewChange(types.Slot{View: tmo.View})
		return
	}
	isBuild, tc := c.pm.ProcessRemoteTmo(tmo)
	if !isBuild {
		return
	}
	log.Debugf("[%v] a tc is built for view %v", c.ID(), tc.View)
	c.viewChange(types.Slot{View: tc.View})
}

func (c *Crackle) advanceSlot(slot types.Slot) {
	if !slot.After(c.pm.GetCurSlot()) {
		return
	}
	if slot.IsViewFinished() {
		c.viewChange(slot.NextView())
		return
	}
	log.Debugf("[%v] advance to slot: %v", c.ID(), slot)

	c.pm.AdvanceSlot(slot)

	if !c.Election.IsLeader(c.ID(), slot.View) {
		return
	}

	// leader tyr to build qc for curSeq-k
	if slot.Seq >= c.k {
		if !c.tryBuildQC(slot) {
			log.Debugf("[%v] cannot build qc in solt: %v, view change", c.ID(), slot)
			c.viewChange(slot.NextView())
			return
		}
		qcSlot := types.Slot{
			View: slot.View,
			Seq:  slot.Seq - c.k,
		}
		qc := &blockchain.QC{
			Leader:    c.ID(),
			Slot:      qcSlot,
			CrackleVM: c.getVM4QC(slot),
			BlockID:   c.bufferedBlockID[qcSlot],
		}
		log.Debugf("[%v] received enough votes to build a QC for slot: %v, block id: %v, current slot: %v", c.ID(), qc.Slot, qc.BlockID, slot)

		c.processCertificate(qc)
	}

	c.DeleteOutdatedVote(slot)

	//	MakeProposal
	if slot.Seq == 0 {
		// drop uncertificated block in previous view
		block, _ := c.bc.GetBlockByID(c.latestQC.BlockID)
		c.lastBlock = block
	}

	qc := c.GetHighQC()
	block := blockchain.MakeBlock(slot, qc, c.lastBlock, c.pd.GeneratePayload(), c.ID())
	log.Debugf("[%v] proposal block for slot: %v, height %v, qc: %v", c.ID(), slot, block.Height, qc.Slot)
	_ = c.ProcessBlock(block)
	// CORE leader wait for vote collection
	c.pm.EventManager.Start(pacemaker.Event{Slot: slot})
}

func (c *Crackle) viewChange(slot types.Slot) {
	if slot.View <= c.pm.GetCurView() {
		return
	}
	log.Debugf("[%v] view change for view: %v", c.ID(), slot.View)

	tmo := &pacemaker.TMO{
		View:   slot.View,
		NodeID: c.ID(),
		HighQC: c.GetHighQC(),
	}
	c.Broadcast(tmo)
	c.advanceSlot(slot)
}

func (c *Crackle) ProcessLocalTmo(slot types.Slot) {
	curSlot := c.pm.GetCurSlot()
	if slot.Before(curSlot) {
		return
	}
	log.Debugf("[%v] process local timeour for slot: %v", c.ID(), slot)

	c.viewChange(slot.NextView())
}

func (c *Crackle) GetHighQC() *blockchain.QC {
	return c.latestQC
}

func (c *Crackle) GetChainStatus() string {
	chainGrowthRate := c.bc.GetChainGrowth()
	blockIntervals := c.bc.GetBlockIntervals()
	return fmt.Sprintf("[%v] The current view is: %v, chain growth rate is: %v, ave block interval is: %v", c.ID(), c.pm.GetCurView(), chainGrowthRate, blockIntervals)
}

func (c *Crackle) processCertificate(qc *blockchain.QC) {
	log.Debugf("[%v] is processing a QC, slot: %v, block id: %v", c.ID(), qc.Slot, qc.BlockID)

	if !qc.Slot.After(c.latestQC.Slot) {
		log.Debugf("[%v] QC slot %v <= high qc slot %v", c.ID(), qc.Slot, c.latestQC.Slot)
		return
	}
	if qc.Leader != c.ID() {
		if !qc.CrackleVM.Verify() {
			log.Warningf("[%v] received a quorum with invalid signatures", c.ID())
			return
		}
	}

	if !c.bc.Exists(qc.BlockID) {
		c.bufferedQCs[qc.BlockID] = qc
		log.Debugf("[%v] a qc is buffered, slot: %v, id: %v", c.ID(), qc.Slot, qc.BlockID)
		return
	}

	c.updateQC(qc)
	c.advanceSlot(qc.Slot.NextSeq())
}

func (c *Crackle) votingRule(block *blockchain.Block) bool {
	return block.QC.Slot.After(c.latestQC.Slot) || c.bc.IsAncestor(c.lockedQC.BlockID, block)
}

func (c *Crackle) updateQC(qc *blockchain.QC) {
	if qc.Slot.After(c.latestQC.Slot) {
		c.latestQC = qc
	} else {
		return
	}

	block1, err := c.bc.GetBlockByID(c.latestQC.BlockID)
	if err != nil {
		return
	}
	if c.latestQC.View == block1.QC.View {
		c.lockedQC = block1.QC
	} else {
		return
	}

	block2, err := c.bc.GetBlockByID(c.lockedQC.BlockID)
	if err != nil {
		return
	}
	if c.lockedQC.View == block2.QC.View {
		c.committedQC = block2.QC
	} else {
		return
	}

	block3, err := c.bc.GetBlockByID(c.committedQC.BlockID)
	if err != nil {
		return
	}

	log.Debugf("[%v] commit block %v in slot: %v", c.ID(), block3.Slot, c.pm.GetCurSlot())

	// forked blocks are found when pruning
	committedBlocks, forkedBlocks, err := c.bc.CommitBlock(block3.ID, c.pm.GetCurView())
	if err != nil {
		log.Errorf("[%v] cannot commit blocks, %v", c.ID(), err)
		return
	}
	for i := len(committedBlocks) - 1; i >= 0; i-- {
		c.committedBlocks <- committedBlocks[i]
	}
	for _, fBlock := range forkedBlocks {
		c.forkedBlocks <- fBlock
	}
}

func (c *Crackle) ProcessEventTmo(event pacemaker.Event) {
	if !event.Slot.Equal(c.pm.GetCurSlot()) {
		return
	}
	log.Debugf("[%v] is processing timeout for event: %v", c.ID(), event.Slot)
	c.FinishSlot(event.Slot)
}
