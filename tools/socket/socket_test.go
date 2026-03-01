package socket

import (
	"math/rand"
	"testing"
	"time"
)

func TestDelay(t *testing.T) {
	//println(time.Now().UnixMilli())
	start := time.Now().UnixMilli()
	//delay := 5
	//err := 5
	rand.Seed(time.Now().UnixNano())
	//max := delay + err
	//min := delay - err

	randDelay := 10 * time.Millisecond
	//println(randDelay)

	//timer := time.NewTimer(randDelay)
	time.Sleep(randDelay)
	//<-timer.C

	end := time.Now().UnixMilli()
	//println(time.Now().UnixMilli())
	println(end - start)
}
