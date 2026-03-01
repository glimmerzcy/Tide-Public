package kauri

import (
	"math/rand"

	"github.com/glimmerzcy/tide/base/blockchain"
	"github.com/glimmerzcy/tide/base/election"
	"github.com/glimmerzcy/tide/base/pacemaker"
	"github.com/glimmerzcy/tide/base/types"
	"github.com/glimmerzcy/tide/tools/bls"
	"github.com/glimmerzcy/tide/tools/crypto"
	"github.com/glimmerzcy/tide/tools/identity"
	"github.com/glimmerzcy/tide/tools/log"
)

type TreeNode struct {
	father   identity.NodeID
	children []identity.NodeID
	height   int
}

type TreeVotes struct {
	slot     types.Slot
	blockID  crypto.Identifier
	avm      *blockchain.AggVoteMap
	total    int
	received int
}

type Core struct {
	n    int
	m    int
	id   int
	f    int
	elec election.Election

	stretch         types.Seq
	nextProposalSeq types.Seq

	bufferedTreeNode  map[types.View]*TreeNode
	bufferedTreeVotes map[crypto.Identifier]*TreeVotes
}

func NewCore(n, m, id int, elec election.Election) *Core {
	c := &Core{
		n:    n,
		m:    m,
		f:    (n - 1) / 3,
		id:   id,
		elec: elec,

		stretch:         1,
		nextProposalSeq: 0,

		bufferedTreeNode:  map[types.View]*TreeNode{},
		bufferedTreeVotes: map[crypto.Identifier]*TreeVotes{},
	}

	return c
}

func (c *Core) NewTreeVotes(vote *blockchain.Vote) *TreeVotes {
	treeNode := c.getTreeNode(vote.View)
	total := len(treeNode.children) + 1
	return &TreeVotes{
		slot:     vote.Slot,
		blockID:  vote.BlockID,
		avm:      blockchain.NewAggVoteMap(),
		total:    total,
		received: 0,
	}
}

func (c *Core) getBufferedVotes(vote *blockchain.Vote) *TreeVotes {
	treeVotes, ok := c.bufferedTreeVotes[vote.BlockID]
	if !ok {
		treeVotes = c.NewTreeVotes(vote)
		c.bufferedTreeVotes[vote.BlockID] = treeVotes
	}
	return treeVotes
}

func (c *Core) bufferVotes(vote *blockchain.Vote) {
	treeVotes := c.getBufferedVotes(vote)
	treeVotes.received++
	treeVotes.avm.MergeMap(vote.AggVoteMap)
}

func (c *Core) isReceivedEnough(vote *blockchain.Vote) bool {
	treeVotes := c.getBufferedVotes(vote)
	// return true if it has enough votes
	return treeVotes.received >= treeVotes.total
}

// makeTreeVotes should be called when has enough votes or timeout to advance view
func (c *Core) makeTreeVotes(blockID crypto.Identifier) *blockchain.Vote {
	treeVotes, ok := c.bufferedTreeVotes[blockID]
	if !ok {
		return nil
	}
	if treeVotes.total <= 0 {
		return nil
	}
	vote := &blockchain.Vote{
		Slot:       treeVotes.slot,
		BlockID:    treeVotes.blockID,
		AggVoteMap: treeVotes.avm,
	}
	treeVotes.total = -1
	return vote
}

func (c *Core) getTreeNode(view types.View) *TreeNode {
	treeNode, ok := c.bufferedTreeNode[view]
	if !ok {
		treeNode = c.randTreeNode(view)
		c.bufferedTreeNode[view] = treeNode
	}
	return treeNode
}

func (c *Core) randTreeNode(view types.View) *TreeNode {
	root := c.elec.FindLeaderFor(view).Node()
	ids := make([]int, 0, c.n-1)
	for i := 1; i <= c.n; i++ {
		if i == root {
			continue
		}
		ids = append(ids, i)
	}
	rand.Seed(int64(view))
	rand.Shuffle(c.n-1, func(i, j int) {
		ids[i], ids[j] = ids[j], ids[i]
	})
	//fmt.Println(ids)

	nodes := make([]*TreeNode, 0, c.n+1)
	for i := 0; i <= c.n; i++ {
		nodes = append(nodes, &TreeNode{})
	}

	nodes[root].height = 3
	for i := 0; i < c.m; i++ {
		inter := ids[i]
		nodes[root].children = append(nodes[root].children, identity.NewNodeID(inter))
		nodes[inter].father = identity.NewNodeID(root)
		nodes[inter].height = 2
		for j := c.m + i; j < c.n-1; j += c.m {
			leaf := ids[j]
			nodes[inter].children = append(nodes[inter].children, identity.NewNodeID(leaf))
			nodes[leaf].father = identity.NewNodeID(inter)
			nodes[leaf].height = 1
		}
	}

	return nodes[c.id]
}

func (c *Core) tryBuildQC(vote *blockchain.Vote) (bool, *bls.AggSig) {
	avm := c.getBufferedVotes(vote).avm
	aggSig := avm.Votes[vote.Slot]

	if aggSig.NumOfNoneZero() >= 2*c.f+1 {
		return true, aggSig
	}
	return false, nil
}

func (ka *Kauri) ProcessBlockInTree(block *blockchain.Block) {
	treeNode := ka.getTreeNode(block.View)
	if treeNode.height == 2 {
		// start timer for vote collection of block
		ka.pm.EventManager.Start(pacemaker.Event{ID: block.ID})
	}
	log.Debugf("[%v] spread to children %v, block slot: %v", ka.ID(), treeNode.children, block.Slot)
	ka.Sends(treeNode.children, block)
}

func (ka *Kauri) SendVote2Father(blockID crypto.Identifier) {
	ka.pm.EventManager.Stop(pacemaker.Event{ID: blockID})
	vote := ka.makeTreeVotes(blockID)
	if vote == nil || vote.AggVoteMap == nil {
		return
	}
	vote.Voter = ka.ID()

	father := ka.getTreeNode(vote.View).father
	log.Debugf("[%v] collect enough votes, block view: %v, votes signers: %v, send to father: %v",
		ka.ID(), vote.View, vote.AggVoteMap, father)
	ka.Send(father, vote)
}
