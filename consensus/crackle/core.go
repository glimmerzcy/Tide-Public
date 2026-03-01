package crackle

import (
	"math/rand"

	"github.com/glimmerzcy/tide/base/blockchain"
	"github.com/glimmerzcy/tide/base/election"
	"github.com/glimmerzcy/tide/base/pacemaker"
	"github.com/glimmerzcy/tide/base/types"
	"github.com/glimmerzcy/tide/tools/crypto"
	"github.com/glimmerzcy/tide/tools/identity"
	"github.com/glimmerzcy/tide/tools/log"
)

type TreeNode struct {
	father   identity.NodeID
	children []identity.NodeID
	height   int
}
type Core struct {
	n int       // total number
	x int       // sampling number
	k types.Seq // the stage to make a qc, x * k = n
	f int

	id   int
	elec election.Election

	bufferedAVM       map[types.View]*blockchain.AggVoteMap
	bufferedBlockID   map[types.Slot]crypto.Identifier
	bufferedTreeNode  map[types.Slot]*TreeNode
	bufferedCommittee map[types.Slot]*TreeNode
}

func NewCore(n, x, id int, elec election.Election) *Core {
	c := &Core{
		n:    n,
		x:    x,
		k:    types.Seq((n + (x - 1)) / x),
		f:    (n - 1) / 3,
		id:   id,
		elec: elec,

		bufferedAVM:       make(map[types.View]*blockchain.AggVoteMap),
		bufferedBlockID:   make(map[types.Slot]crypto.Identifier),
		bufferedTreeNode:  make(map[types.Slot]*TreeNode),
		bufferedCommittee: make(map[types.Slot]*TreeNode),
	}
	return c
}

func (c *Core) getTreeNode(slot types.Slot) *TreeNode {
	treeNode, ok := c.bufferedTreeNode[slot]
	if !ok {
		treeNode = c.randTreeNode(slot, c.id)
		c.bufferedTreeNode[slot] = treeNode
	}
	return treeNode
}

func (c *Core) getCommittee(slot types.Slot) *TreeNode {
	treeNode, ok := c.bufferedCommittee[slot]
	if !ok {
		treeNode = c.randTreeNode(slot, 0)
		c.bufferedCommittee[slot] = treeNode
	}
	return treeNode
}

func (c *Core) randTreeNode(slot types.Slot, id int) *TreeNode {
	ids := make([]int, 0, c.n)
	for i := 1; i <= c.n; i++ {
		ids = append(ids, i)
	}
	rand.Seed(int64(slot.View))
	rand.Shuffle(c.n-1, func(i, j int) {
		ids[i], ids[j] = ids[j], ids[i]
	})

	group := int(slot.Seq % c.k)
	first := group * c.x
	ids = append(ids[first:], ids[:first]...)

	nodes := make([]*TreeNode, 0, c.n+1)
	for i := 0; i <= c.n; i++ {
		nodes = append(nodes, &TreeNode{})
	}

	root := 0
	nodes[root].height = 3
	for i := 0; i < c.x; i++ {
		inter := ids[i]
		nodes[root].children = append(nodes[root].children, identity.NewNodeID(inter))
		nodes[inter].father = identity.NewNodeID(root)
		nodes[inter].height = 2
		for j := c.x + i; j < c.n; j += c.x {
			leaf := ids[j]
			nodes[inter].children = append(nodes[inter].children, identity.NewNodeID(leaf))
			nodes[leaf].father = identity.NewNodeID(inter)
			nodes[leaf].height = 1
		}
	}
	return nodes[id]
}

func (c *Core) bufferAVM(vote *blockchain.Vote) {
	c.getBufferedAVM(vote.View).MergeMap(vote.AggVoteMap)
}

func (c *Core) getBufferedAVM(view types.View) *blockchain.AggVoteMap {
	_, ok := c.bufferedAVM[view]
	if !ok {
		c.bufferedAVM[view] = blockchain.NewAggVoteMap()
	}
	return c.bufferedAVM[view]
}

func (c *Core) tryBuildQC(slot types.Slot) bool {
	avm := c.getBufferedAVM(slot.View)
	cnt := 0
	for _, aggSig := range avm.Votes {
		cnt += aggSig.NumOfNoneZero()
	}
	return cnt >= 2*c.f+1
}

func (c *Core) getVM4QC(slot types.Slot) *blockchain.AggVoteMap {
	avm := c.getBufferedAVM(slot.View)
	return blockchain.CopyAggVoteMap(avm)
}

func (c *Core) DeleteOutdatedVote(slot types.Slot) {
	if slot.Seq < c.k {
		return
	}
	// only reserve last k seq
	slot.Seq -= c.k
	c.getBufferedAVM(slot.View).DeleteOutdatedSig(slot)
}

func (c *Crackle) FinishSlot(slot types.Slot) {
	log.Debugf("[%v] Finish slot %v", c.ID(), slot)
	c.pm.EventManager.Stop(pacemaker.Event{Slot: slot})
	c.advanceSlot(slot.NextSeq())
}
