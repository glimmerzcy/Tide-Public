package bls

import (
	"math/rand"

	"github.com/glimmerzcy/tide/base/config"
	"github.com/glimmerzcy/tide/tools/crypto"
	pbls "github.com/protolambda/bls12-381-util"
)

type SigManager struct {
	n  int
	id int
	// KeyPairGroup
	kpg []*KeyPair
	// 暂时用不上了，公钥可能的范围太大了，可以用快速幂来计算
	// PublicKeyMatrix
	pkm [][]*PublicKey
}

var DefaultManager *SigManager

const randSeed = 998244353
const publicKeyMaxBufferTimes = 256

func init() {
	// set randSeed to keep same key
	rand.Seed(randSeed)
	DefaultManager = InitSigManager(config.GetConfig().N())
}

func Init() {
	// set randSeed to keep same key
	rand.Seed(randSeed)
	DefaultManager = InitSigManager(config.GetConfig().N())
}

// InitSigManager id between 0 to n, include
func InitSigManager(n int) *SigManager {
	dm := &SigManager{
		n:   n + 1,
		id:  0,
		kpg: make([]*KeyPair, n+1),
		pkm: make([][]*PublicKey, n+1),
	}
	for i := 0; i <= n; i++ {
		dm.kpg[i] = NewKeyPair()

		// calculate 2 ^ (1 to 256) times of PublicKey
		dm.pkm[i] = make([]*PublicKey, publicKeyMaxBufferTimes)
		dm.pkm[i][1] = dm.kpg[i].PublicKey
		for j := 2; j < publicKeyMaxBufferTimes; j++ {
			// pk_i * (2 ^ j)
			dm.pkm[i][j], _ = pbls.AggregatePubkeys([]*PublicKey{dm.pkm[i][j-1], dm.pkm[i][j-1]})
		}
	}
	return dm
}

func GetSigManager(id int) *SigManager {
	return &SigManager{
		n:   DefaultManager.n,
		id:  id,
		kpg: DefaultManager.kpg,
		pkm: DefaultManager.pkm,
	}
}

func (sm *SigManager) Sign(id crypto.Identifier) *AggSig {
	msg := crypto.IDToByte(id)
	sig := pbls.Sign(sm.kpg[sm.id].SecretKey, msg)
	pkc := make([]uint32, sm.n)
	pkc[sm.id] = 1
	return &AggSig{
		BlockID:          id,
		Signature:        sig,
		PublicKeyCounter: pkc,
	}
}

func (sm *SigManager) Verify(as *AggSig) bool {
	pks := make([]*PublicKey, 0)
	pkc := as.PublicKeyCounter
	for i := range pkc {
		if pkc[i] != 0 {
			pk, _ := sm.QuickPubKey(i, pkc[i])
			pks = append(pks, pk)
		}
	}
	// verify
	return pbls.FastAggregateVerify(pks, crypto.IDToByte(as.BlockID), as.Signature)
}

// 快速幂计算公钥的多倍, 返回  pk_i * times
func (sm *SigManager) QuickPubKey(i int, times uint32) (*PublicKey, error) {
	pks := make([]*PublicKey, 0)
	baseID := 1
	for times > 0 {
		if times%2 == 1 {
			// pk_i * 2 ^ baseID
			pks = append(pks, sm.pkm[i][baseID])
		}
		baseID += 1
		times /= 2
	}
	return pbls.AggregatePubkeys(pks)
}
