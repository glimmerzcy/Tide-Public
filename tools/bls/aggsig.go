package bls

import (
	"github.com/glimmerzcy/tide/tools/crypto"
	pbls "github.com/protolambda/bls12-381-util"
)

type AggSig struct {
	BlockID   crypto.Identifier
	Signature *Signature
	// 注意能支持的范围，大概是r = 16, n = 1000
	PublicKeyCounter []uint32
}

func MergeAggSig(ass []*AggSig) *AggSig {
	m := len(ass)
	sigs := make([]*Signature, m)

	l := len(ass[0].PublicKeyCounter)
	pkc := make([]uint32, l)

	for i := range ass {
		sigs[i] = ass[i].Signature
		for j := range pkc {
			pkc[j] += ass[i].PublicKeyCounter[j]
		}
	}

	sig, _ := pbls.Aggregate(sigs)
	return &AggSig{
		BlockID:          ass[0].BlockID,
		Signature:        sig,
		PublicKeyCounter: pkc,
	}
}

func MergeAggSig2(as1 *AggSig, as2 *AggSig) *AggSig {
	l := len(as1.PublicKeyCounter)
	pkc := make([]uint32, l)
	for i := range pkc {
		pkc[i] = as1.PublicKeyCounter[i] + as2.PublicKeyCounter[i]
	}
	sig, _ := pbls.Aggregate([]*Signature{as1.Signature, as2.Signature})
	return &AggSig{
		BlockID:          as1.BlockID,
		Signature:        sig,
		PublicKeyCounter: pkc,
	}
}

func (as *AggSig) NumOfNoneZero() int {
	res := 0
	for _, val := range as.PublicKeyCounter {
		if val > 0 {
			res++
		}
	}
	return res
}
