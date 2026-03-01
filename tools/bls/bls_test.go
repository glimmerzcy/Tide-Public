package bls

import (
	"fmt"
	"testing"
)

func Test5(t *testing.T) {
	msg, _ := generateRandomBytes(256)

	sm1 := GetSigManager(2)
	as1 := sm1.Sign(msg)
	fmt.Println(sm1.Verify(as1), as1)

	sm2 := GetSigManager(5)
	as2 := sm2.Sign(msg)
	fmt.Println(sm2.Verify(as2), as2)
	fmt.Println(sm2.Verify(as1), as2)

}

func Test6(t *testing.T) {
	// 跑一次需要0.01秒
	msg, _ := generateRandomBytes(256)

	ass := make([]*AggSig, 0)
	for i := 3; i < 50; i += 2 {
		smi := GetSigManager(i)

		for j := 0; j < i%3; j++ {
			ass = append(ass, smi.Sign(msg))

		}
	}

	as := MergeAggSig(ass)
	fmt.Println(DefaultManager.Verify(as), as)

}
