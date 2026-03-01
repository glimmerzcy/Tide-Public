package tide

import (
	"github.com/glimmerzcy/tide/base/blockchain"
	"github.com/glimmerzcy/tide/base/election"
	"github.com/glimmerzcy/tide/base/types"
	"github.com/glimmerzcy/tide/consensus/tide/topology"
	"github.com/glimmerzcy/tide/tools/bls"
	"github.com/glimmerzcy/tide/tools/identity"
	"github.com/glimmerzcy/tide/tools/log"
)

type GraphNode struct {
	id       int
	vertices []*GraphVertex
}

type GraphVertex struct {
	id           identity.NodeID
	vertexID     int
	Predecessors []*GraphVertex
	Successors   []*GraphVertex
}

type Core struct {
	n    int
	r, k int
	// append layer
	a    int
	f    int
	id   int
	elec election.Election

	bufferedGraphNode map[types.View]*GraphNode

	// CORE tide topology
	graph *topology.Graph

	bufferedAVM map[types.View]*blockchain.AggVoteMap
}

func NewCore(n, r, k, a, id int, elec election.Election) *Core {
	c := &Core{
		n:    n,
		r:    r,
		k:    k,
		a:    a,
		f:    (n - 1) / 3,
		id:   id,
		elec: elec,

		bufferedGraphNode: map[types.View]*GraphNode{},
		bufferedAVM:       map[types.View]*blockchain.AggVoteMap{},

		graph: topology.NewGraph(n, r, k, a, topology.OptimallyConnectLayers),
	}

	return c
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

func (c *Core) cleanBufferedAVM(view types.View) {
	c.bufferedAVM[view] = blockchain.NewAggVoteMap()
}

func (c *Core) tryBuildQC(vote *blockchain.Vote) (s types.Slot, sig *bls.AggSig) {
	avm := c.getBufferedAVM(vote.View)

	s = types.ZeroSlot
	for slot, aggSig := range avm.Votes {
		if aggSig.NumOfNoneZero() >= 2*c.f+1 {
			if slot.After(s) {
				s = slot
				sig = aggSig
			}
		}
	}
	return s, sig
}

func (td *Tide) sendBlock2Succ(block *blockchain.Block) {
	// CORE spread block to children
	children := td.getGraphNode(block.View).vertices[block.VertexID].Successors
	//log.Debugf("[%v] spread to children %v, block view: %v, round: %v", td.ID(), children, block.View, block.Round)

	// set vertexID for each child, then send
	for _, v := range children {
		log.Debugf("[%v] spread to children %v, block view: %v, round: %v, vertexID: %v, real id: %v", td.ID(), v.id, block.View, block.Round, v.vertexID, v.id)
		block.VertexID = v.vertexID
		td.Send(v.id, block)
	}
}

func (td *Tide) sendVote2Pred(block *blockchain.Block) {
	father := td.getGraphNode(block.View).vertices[block.VertexID].Predecessors
	// root
	if len(father) == 0 {
		return
	}
	// send vote to every father
	avm := td.getBufferedAVM(block.View)
	avm.DeleteOutdatedSig(td.latestQC.Slot)
	for _, v := range father {
		vote := &blockchain.Vote{
			Slot:       block.Slot,
			BlockID:    block.ID,
			AggVoteMap: avm,
			Voter:      td.ID(),
		}
		td.Send(v.id, vote)
		log.Debugf("[%v] send vote to pred: %v, avm: %v", td.ID(), v.id, avm)
	}
	td.cleanBufferedAVM(block.View)
	return
}
