package pacemaker

import (
	"github.com/glimmerzcy/tide/base/blockchain"
	"github.com/glimmerzcy/tide/base/types"
	"github.com/glimmerzcy/tide/tools/crypto"
	"github.com/glimmerzcy/tide/tools/identity"
)

// TMO is NewView message. NodeID has advanced to View.
type TMO struct {
	View   types.View
	NodeID identity.NodeID
	HighQC *blockchain.QC
}

type TC struct {
	types.View
	crypto.AggSig
	crypto.Signature
}

func NewTC(view types.View, requesters map[identity.NodeID]*TMO) *TC {
	// TODO: add crypto
	return &TC{View: view}
}
