package blockchain

import (
	"github.com/glimmerzcy/tide/base/types"
	"github.com/glimmerzcy/tide/tools/bls"
)

type AggVoteMap struct {
	Votes map[types.Slot]*bls.AggSig
}

func NewAggVoteMap() *AggVoteMap {
	return &AggVoteMap{Votes: make(map[types.Slot]*bls.AggSig)}
}

func NewAggVoteMapFromSig(slot types.Slot, sig *bls.AggSig) *AggVoteMap {
	avm := NewAggVoteMap()
	avm.Votes[slot] = sig
	return avm
}

func CopyAggVoteMap(avm2 *AggVoteMap) *AggVoteMap {
	avm := NewAggVoteMap()
	for slot, sig := range avm2.Votes {
		avm.Votes[slot] = sig
	}
	return avm
}

func (avm *AggVoteMap) MergeMap(avm2 *AggVoteMap) {
	for slot, sig := range avm2.Votes {
		aggsig, ok := avm.Votes[slot]
		if !ok {
			aggsig = sig
		} else {
			aggsig = bls.MergeAggSig2(aggsig, sig)
		}
		avm.Votes[slot] = aggsig
	}
}

func (avm *AggVoteMap) DeleteOutdatedSig(slot types.Slot) {
	for s := range avm.Votes {
		if !s.After(slot) {
			delete(avm.Votes, s)
		}
	}
}

func (avm *AggVoteMap) Verify() bool {
	manager := bls.GetSigManager(0)
	for _, sig := range avm.Votes {
		if !manager.Verify(sig) {
			return false
		}
	}
	return true
}
