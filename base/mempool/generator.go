package mempool

import (
	"github.com/glimmerzcy/tide/base/db"
	"github.com/glimmerzcy/tide/base/message"
	"time"
)

type Generator struct {
	bsize int
	psize int
	txs   []*message.Transaction
}

func NewGenerator(bsize, psize int) *Generator {
	txs := make([]*message.Transaction, bsize)
	for i := range txs {
		txs[i] = &message.Transaction{
			Command:    db.Command{Value: make(db.Value, psize)},
			Properties: nil,
			Timestamp:  time.Now(),
			NodeID:     "",
			ID:         "",
			C:          nil,
		}
	}

	return &Generator{
		bsize: bsize,
		psize: psize,
		txs:   txs,
	}
}

func (g *Generator) GetTxs() []*message.Transaction {
	txs := make([]*message.Transaction, g.bsize)
	for i := range txs {
		txs[i] = &message.Transaction{
			Command:    g.txs[i].Command,
			Properties: nil,
			Timestamp:  time.Now(),
			NodeID:     "",
			ID:         "",
			C:          nil,
		}
	}
	return txs
}
