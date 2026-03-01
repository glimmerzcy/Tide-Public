package bls

import (
	"fmt"
	bls1 "github.com/protolambda/bls12-381-util"
	"math/rand"
	"testing"
	"time"
)

// generateRandomBytes 生成指定长度的随机字节串
func generateRandomBytes(length int) ([]byte, error) {
	randomBytes := make([]byte, length)
	_, err := rand.Read(randomBytes)
	if err != nil {
		return nil, err
	}
	return randomBytes, nil
}

func Test1(t *testing.T) {
	//bls1.Aggregate()
	_ = bls1.Signature{}
	//bls1.SecretKey{}
	b32, _ := generateRandomBytes(32)
	//println(b32)
	fmt.Println(b32, len(b32))
	sk := bls1.SecretKey{}
	err := sk.Deserialize((*[32]byte)(b32))
	fmt.Println("sec key", sk)
	ssk := sk.Serialize()
	fmt.Println(ssk)
	if err != nil {
		return
	}

	pk, err := bls1.SkToPk(&sk)
	if err != nil {
		return
	}
	fmt.Println("pub key:", pk)

	msg, _ := generateRandomBytes(1000)
	sig := bls1.Sign(&sk, msg)
	fmt.Println("sig", sig)

	ssig := sig.Serialize()
	fmt.Println(ssig)

	//ssig[5] = 1

	rsig := bls1.Signature{}
	err = rsig.Deserialize(&ssig)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(rsig)

	res := bls1.Verify(pk, msg, &rsig)
	fmt.Println("res", res)

	msg2, _ := generateRandomBytes(2000)
	sig2 := bls1.Sign(&sk, msg2)
	res2 := bls1.Verify(pk, msg, sig2)
	fmt.Println(res2)
}

func Test2(t *testing.T) {
	N := 5000
	msg, _ := generateRandomBytes(256)
	pks := make([]*bls1.Pubkey, N)
	sks := make([]*bls1.SecretKey, N)
	sig := make([]*bls1.Signature, N)
	for i := 0; i < N; i++ {
		b32, _ := generateRandomBytes(32)
		sks[i] = &bls1.SecretKey{}
		err := sks[i].Deserialize((*[32]byte)(b32))
		if err != nil {
			fmt.Println(err)
			return
		}
		pks[i], err = bls1.SkToPk(sks[i])
		if err != nil {
			fmt.Println(err)
			return
		}
		sig[i] = bls1.Sign(sks[i], msg)
	}

	aggsig, err := bls1.Aggregate(sig)
	if err != nil {
		fmt.Println(err)
		return
	}

	t1 := time.Now()
	res := bls1.FastAggregateVerify(pks, msg, aggsig)
	t2 := time.Now()
	dt := t2.Sub(t1).Nanoseconds()
	fmt.Println(res, dt)

	t3 := time.Now()
	_, err = bls1.AggregatePubkeys(pks)
	if err != nil {
		return
	}
	res2 := bls1.Verify(pks[1], msg, aggsig)
	t4 := time.Now()
	dt = t4.Sub(t3).Nanoseconds()
	fmt.Println(res2, dt)

}

func Test3(t *testing.T) {
	N := 10
	msg, _ := generateRandomBytes(256)
	pks := make([]*bls1.Pubkey, N)
	sks := make([]*bls1.SecretKey, N)
	sig := make([]*bls1.Signature, N)
	for i := 0; i < N; i++ {
		b32, _ := generateRandomBytes(32)
		sks[i] = &bls1.SecretKey{}
		err := sks[i].Deserialize((*[32]byte)(b32))
		if err != nil {
			fmt.Println(err)
			return
		}
		pks[i], err = bls1.SkToPk(sks[i])
		if err != nil {
			fmt.Println(err)
			return
		}
		sig[i] = bls1.Sign(sks[i], msg)
	}

	sig = append(sig, bls1.Sign(sks[1], msg))
	sig = append(sig, bls1.Sign(sks[2], msg))
	pks = append(pks, pks[1])
	pks = append(pks, pks[2])

	aggsig, err := bls1.Aggregate(sig)
	if err != nil {
		fmt.Println(err)
		return
	}

	t1 := time.Now()
	res := bls1.FastAggregateVerify(pks, msg, aggsig)
	t2 := time.Now()
	dt := t2.Sub(t1).Nanoseconds()
	fmt.Println(res, dt)
}
