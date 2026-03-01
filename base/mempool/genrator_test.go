package mempool

import (
	"fmt"
	"testing"
)

func Test1(t *testing.T) {
	g := NewGenerator(400, 256)
	txs := g.GetTxs()
	fmt.Println(len(txs), len(txs[26].Command.Value))
}
