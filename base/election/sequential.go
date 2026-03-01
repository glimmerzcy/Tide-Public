package election

import (
	"github.com/glimmerzcy/tide/base/types"
	"github.com/glimmerzcy/tide/tools/identity"
)

// Sequential leader election
// n: number of nodes
type Sequential struct {
	n int
}

func NewSequential(n int) *Sequential {
	return &Sequential{
		n: n,
	}
}

func (seq *Sequential) IsLeader(id identity.NodeID, view types.View) bool {
	return seq.FindLeaderFor(view) == id
}

func (seq *Sequential) FindLeaderFor(view types.View) identity.NodeID {
	return identity.NewNodeID(int(view)%seq.n + 1)
}
