package replica

import (
	"github.com/glimmerzcy/tide/base/blockchain"
	"github.com/glimmerzcy/tide/base/pacemaker"
	"github.com/glimmerzcy/tide/base/types"
)

type Safety interface {
	ProcessBlock(block *blockchain.Block) error
	ProcessVote(vote *blockchain.Vote)
	ProcessRemoteTmo(tmo *pacemaker.TMO)
	ProcessLocalTmo(slot types.Slot)
	ProcessEventTmo(event pacemaker.Event)
	GetChainStatus() string
}
