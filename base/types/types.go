package types

import (
	"fmt"
	"math"

	"github.com/glimmerzcy/tide/base/config"
)

type View int
type Seq int

type Slot struct {
	View
	Seq
}

func (s Slot) String() string {
	return fmt.Sprintf("(View=%d, Seq=%d)", s.View, s.Seq)
}

func (s Slot) Equal(other Slot) bool {
	return s.View == other.View && s.Seq == other.Seq
}

func (s Slot) Before(other Slot) bool {
	if s.View < other.View {
		return true
	}
	if s.View > other.View {
		return false
	}
	return s.Seq < other.Seq
}

func (s Slot) After(other Slot) bool {
	if s.View > other.View {
		return true
	}
	if s.View < other.View {
		return false
	}
	return s.Seq > other.Seq
}

func (s Slot) NextSeq() Slot {
	if s.IsViewFinished() {
		return s.NextView()
	} else {
		return Slot{s.View, s.Seq + 1}
	}
}

func (s Slot) NextView() Slot {
	return Slot{s.View + 1, 0}
}

var ZeroSlot = Slot{View: 0, Seq: 0}
var GenesisSlot = Slot{View: 0, Seq: math.MaxInt}

func (s Slot) IsViewFinished() bool {
	return s.Seq >= Seq(config.GetConfig().MaxSeq)
}
