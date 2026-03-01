package mempool

import (
	"github.com/glimmerzcy/tide/base/config"
	"github.com/glimmerzcy/tide/base/message"
)

type Producer struct {
	mempool *MemPool
}

var defaultGenerator *Generator

func NewProducer() *Producer {

	// local generator
	defaultGenerator = NewGenerator(config.GetConfig().BSize, config.GetConfig().PayloadSize)

	return &Producer{
		mempool: NewMemPool(),
	}
}

//func (pd *Producer) GeneratePayload() []*message.Transaction {
//	return pd.mempool.some(config.Configuration.BSize)
//}

func (pd *Producer) GeneratePayload() []*message.Transaction {
	// generate locally
	if config.GetConfig().LocalGenerate {
		return defaultGenerator.GetTxs()
	} else {
		return pd.mempool.some(config.Configuration.BSize)
	}
}

func (pd *Producer) AddTxn(txn *message.Transaction) {
	pd.mempool.addNew(txn)
}

func (pd *Producer) AddTxs(txs []*message.Transaction) {
	pd.mempool.insertBatch(txs)
}
