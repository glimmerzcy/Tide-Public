package blockchain

import (
	"time"

	"github.com/glimmerzcy/tide/base/message"
	"github.com/glimmerzcy/tide/tools/crypto"
	"github.com/glimmerzcy/tide/tools/identity"

	"github.com/glimmerzcy/tide/base/types"
)

type Block struct {
	Height int
	types.Slot
	QC        *QC
	Proposer  identity.NodeID
	Timestamp time.Time
	Payload   []*message.Transaction
	PrevID    crypto.Identifier
	Sig       crypto.Signature
	ID        crypto.Identifier
	Ts        time.Duration

	// CORE Round for kauri and tide
	Round int
	TideK int
	TideR int
	TideA int

	// CORE VertexID for tide
	VertexID int
}

type rawBlock struct {
	types.Slot
	QC       *QC
	Proposer identity.NodeID
	Payload  []string
	PrevID   crypto.Identifier
	Sig      crypto.Signature
	ID       crypto.Identifier
}

func MakeBlock(slot types.Slot, qc *QC, parent *Block, payload []*message.Transaction, proposer identity.NodeID) *Block {
	b := new(Block)
	b.Slot = slot
	b.Proposer = proposer
	b.QC = qc
	b.Payload = payload
	b.PrevID = parent.ID
	b.Height = parent.Height + 1
	b.makeID(proposer)
	return b
}

func (b *Block) makeID(nodeID identity.NodeID) {
	raw := &rawBlock{
		Slot:     b.Slot,
		Proposer: b.Proposer,
		PrevID:   b.PrevID,
	}
	var payloadIDs []string
	for _, txn := range b.Payload {
		payloadIDs = append(payloadIDs, txn.ID)
	}
	raw.Payload = payloadIDs
	b.ID = crypto.MakeID(raw)
	b.Sig, _ = crypto.PrivSign(crypto.IDToByte(b.ID), nodeID, nil)
}

var GenesisBlock = &Block{
	QC:        GenesisQC,
	Proposer:  "",
	Timestamp: time.Now(),
	Payload:   nil,
	PrevID:    crypto.Identifier{},
	Sig:       nil,
	ID:        GenesisQC.BlockID,
	Ts:        0,
}
