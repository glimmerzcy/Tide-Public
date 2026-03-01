package bls

import (
	pbls "github.com/protolambda/bls12-381-util"
	"math/rand"
)

type PublicKey = pbls.Pubkey
type SecretKey = pbls.SecretKey
type Signature = pbls.Signature

type KeyPair struct {
	*SecretKey
	*PublicKey
}

func NewKeyPair() *KeyPair {
	// Generate secret key
	sk := &pbls.SecretKey{}
	//const secretKeyBytesLen = 32
	randomBytes := make([]byte, 32)
	_, _ = rand.Read(randomBytes)
	_ = sk.Deserialize((*[32]byte)(randomBytes))

	// Generate public key
	pk, _ := pbls.SkToPk(sk)

	return &KeyPair{
		SecretKey: sk,
		PublicKey: pk,
	}
}

func (kp *KeyPair) Sign(msg []byte) []byte {
	sig := pbls.Sign(kp.SecretKey, msg).Serialize()
	return sig[:]
}
