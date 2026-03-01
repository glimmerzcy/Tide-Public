package crypto

import (
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"math/big"

	"github.com/glimmerzcy/tide/base/config"
	"github.com/glimmerzcy/tide/tools/identity"
)

// SigningAlgorithm is an identifier for a signing algorithm and curve.

//type SigningAlgorithm string

// String returns the string representation of this signing algorithm.
// func (f SigningAlgorithm) String() string {
//	return [...]string{"UNKNOWN", "BLS_BLS12381", "ECDSA_P256", "ECDSA_SECp256k1"}[f]
//}

const (
	// Supported signing algorithms
	//UnknownSigningAlgorithm SigningAlgorithm = iota
	BLS_BLS12381    = "BLS_BLS12381"
	ECDSA_P256      = "ECDSA_P256"
	ECDSA_SECp256k1 = "ECDSA_SECp256k1"
)

var keys []PrivateKey
var pubKeys []PublicKey

// PrivateKey is an unspecified signature scheme private key
type PrivateKey interface {
	// Algorithm returns the signing algorithm related to the private key.
	Algorithm() string
	// KeySize return the key size in bytes.
	// KeySize() int
	// Sign generates a signature using the provided hasher.
	Sign([]byte, Hasher) (Signature, error)
	// PublicKey returns the public key.
	PublicKey() PublicKey
	// Encode returns a bytes representation of the private key
	//Encode() ([]byte, error)
}

// PublicKey is an unspecified signature scheme public key.
type PublicKey interface {
	// Algorithm returns the signing algorithm related to the public key.
	Algorithm() string
	// KeySize return the key size in bytes.
	//KeySize() int
	// Verify verifies a signature of an input message using the provided hasher.
	Verify(Signature, Hash) (bool, error)
	// Encode returns a bytes representation of the public key.
	//Encode() ([]byte, error)
}

// generateDeterministicPrivateKey 根据节点 ID 生成确定性的 ECDSA P-256 私钥。
// 直接从 ID 派生私钥，
// 算法：使用 HKDF 风格的密钥派生，确保生成的私钥在曲线阶 N 的有效范围内。
func generateDeterministicPrivateKey(curve elliptic.Curve, id identity.NodeID) (*ecdsa.PrivateKey, error) {
	// 使用节点 ID 作为种子
	var seedInput [8]byte
	binary.LittleEndian.PutUint64(seedInput[:], uint64(id.Node()))

	// 通过多轮哈希找到一个有效的私钥
	for counter := uint64(0); counter < 1000; counter++ {
		// 构造哈希输入: node_id_hash || counter
		h1 := sha256.Sum256(seedInput[:])

		// 添加 counter 以支持 rejection sampling
		var counterBytes [8]byte
		binary.LittleEndian.PutUint64(counterBytes[:], counter)

		// 最终哈希
		combined := append(h1[:], counterBytes[:]...)
		privateKeyBytes := sha256.Sum256(combined)

		// 使用 crypto/ecdh 包来验证私钥并计算公钥
		ecdhCurve := ecdh.P256()
		ecdhPriv, err := ecdhCurve.NewPrivateKey(privateKeyBytes[:])
		if err != nil {
			// 私钥字节无效，尝试下一个 counter
			continue
		}

		// 获取公钥字节
		// ECDH P-256 公钥格式是未压缩的: 0x04 || X (32 bytes) || Y (32 bytes)
		ecdhPub := ecdhPriv.PublicKey()
		pubBytes := ecdhPub.Bytes()

		// 确保格式正确
		if len(pubBytes) != 65 || pubBytes[0] != 0x04 {
			continue
		}

		x := new(big.Int).SetBytes(pubBytes[1:33])
		y := new(big.Int).SetBytes(pubBytes[33:65])

		// 构造 ECDSA 私钥
		priv := &ecdsa.PrivateKey{
			PublicKey: ecdsa.PublicKey{
				Curve: curve,
				X:     x,
				Y:     y,
			},
			D: new(big.Int).SetBytes(privateKeyBytes[:]),
		}

		return priv, nil
	}

	return nil, errors.New("failed to generate valid private key after 1000 attempts")
}

func SetKeys() error {
	keys = make([]PrivateKey, config.GetConfig().N())
	pubKeys = make([]PublicKey, config.GetConfig().N())
	var err error
	for i := 0; i < config.GetConfig().N(); i++ {
		keys[i], err = GenerateKey(config.GetConfig().GetSignatureScheme(), identity.NewNodeID(i+1))
		if err != nil {
			return err
		}
		pubKeys[i] = keys[i].PublicKey()
	}
	return nil
}

func GenerateKey(signer string, id identity.NodeID) (PrivateKey, error) {
	if signer == ECDSA_P256 {
		pubkeyCurve := elliptic.P256()
		// 使用确定性密钥生成，直接从节点 ID 派生私钥
		// 这确保了跨进程、跨平台的一致性
		priv, err := generateDeterministicPrivateKey(pubkeyCurve, id)
		if err != nil {
			return nil, err
		}
		privKey := &ecdsa_p256_PrivateKey{SignAlg: signer, PrivateKey: priv}
		return privKey, nil
	} else if signer == ECDSA_SECp256k1 {
		return nil, nil
	} else if signer == BLS_BLS12381 {
		return nil, nil
	} else {
		return nil, errors.New("Invalid signature scheme!")
	}
}

// Use the following functions for signing and verification.

func PrivSign(data []byte, nodeID identity.NodeID, hasher Hasher) (Signature, error) {
	return keys[nodeID.Node()-1].Sign(data, hasher)
}

func PubVerify(sig Signature, data []byte, nodeID identity.NodeID) (bool, error) {
	return pubKeys[nodeID.Node()-1].Verify(sig, data)
}

func VerifyQuorumSignature(aggregatedSigs AggSig, blockID Identifier, aggSigners []identity.NodeID) (bool, error) {
	var sigIsCorrect bool
	var errAgg error
	for i, signer := range aggSigners {
		sigIsCorrect, errAgg = PubVerify(aggregatedSigs[i], IDToByte(blockID), signer)
		if errAgg != nil {
			return false, errAgg
		}
		if sigIsCorrect == false {
			return false, nil
		}
	}
	return true, nil
}
