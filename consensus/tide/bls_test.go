package tide

import (
	"fmt"
	"testing"
	"time"

	"github.com/glimmerzcy/tide/base/blockchain"
	"github.com/glimmerzcy/tide/tools/bls"
	"github.com/glimmerzcy/tide/tools/crypto"
)

func TestBLS(t *testing.T) {
	block := &blockchain.Block{
		QC:        nil,
		Proposer:  "",
		Timestamp: time.Time{},
		Payload:   nil,
		PrevID:    crypto.Identifier{},
		Sig:       nil,
		ID:        crypto.Identifier{},
		Ts:        0,
		Round:     0,
		VertexID:  0,
	}

	m1 := bls.GetSigManager(1)

	aggsig := m1.Sign(block.ID)

	vote := &blockchain.Vote{
		AggVoteMap: blockchain.NewAggVoteMapFromSig(block.Slot, aggsig),
		Voter:      "1",
	}

	fmt.Println(vote.AggVoteMap.Verify())

}
