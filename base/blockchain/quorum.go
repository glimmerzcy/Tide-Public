package blockchain

import (
	"fmt"

	"github.com/glimmerzcy/tide/base/config"
	"github.com/glimmerzcy/tide/tools/bls"
	"github.com/glimmerzcy/tide/tools/crypto"
	"github.com/glimmerzcy/tide/tools/identity"
	"github.com/glimmerzcy/tide/tools/log"

	"github.com/glimmerzcy/tide/base/types"
)

type Vote struct {
	types.Slot
	Voter   identity.NodeID
	BlockID crypto.Identifier
	crypto.Signature
	AggVoteMap *AggVoteMap
}

type QC struct {
	Leader identity.NodeID
	types.Slot
	BlockID crypto.Identifier
	Signers []identity.NodeID
	crypto.AggSig
	crypto.Signature

	// CORE Crackle VoteMap
	CrackleVM *AggVoteMap

	// CORE AggVoteMap
	BLSSig *bls.AggSig
}

var ZeroQC = &QC{Slot: types.ZeroSlot}
var GenesisQC = &QC{Slot: types.GenesisSlot}

func (qc *QC) Verify() bool {
	return bls.GetSigManager(qc.Leader.Node()).Verify(qc.BLSSig)
}

func init() {
	GenesisQC.Leader = identity.NewNodeID(0)
	GenesisQC.BLSSig = bls.GetSigManager(GenesisQC.Leader.Node()).Sign(GenesisQC.BlockID)
	GenesisQC.CrackleVM = NewAggVoteMap()
}

// Votes for crackle
type Votes struct {
	Signers   []identity.NodeID
	Signature []crypto.Signature
}

type VotesSet struct {
	n    int
	x    int
	k    int
	len  int
	base types.View
	Set  []*Votes
}

func NewVotes(x int) *Votes {
	return &Votes{
		Signers:   make([]identity.NodeID, 0, x),
		Signature: make([]crypto.Signature, 0, x),
	}
}

func (v *Votes) Append(vote *Vote) {
	v.Signers = append(v.Signers, vote.Voter)
	v.Signature = append(v.Signature, vote.Signature)
}

func (v *Votes) Appends(v2 *Votes) {
	v.Signers = append(v.Signers, v2.Signers...)
	v.Signature = append(v.Signature, v2.Signature...)
}

func (v *Votes) Length() int {
	return len(v.Signers)
}

func NewVotesSet(n, x, k, len int, baseView types.View) *VotesSet {
	vs := &VotesSet{
		base: baseView,
		n:    n,
		x:    x,
		k:    k,
		len:  len,
		Set:  make([]*Votes, 0, len),
	}
	for i := 0; i < len; i++ {
		vs.Set = append(vs.Set, NewVotes(x))
	}
	return vs
}

func (vs *VotesSet) Append(vote *Vote) {
	subView := int(vs.base - vote.View)
	// if the vote is too old, ignore it
	if subView >= vs.k {
		return
	}
	log.Debugf("%v %v %v", vs.base, vote.View, subView)
	vs.Set[subView].Append(vote)
}

func (vs *VotesSet) Shift() {
	for i := vs.len - 1; i > 0; i-- {
		vs.Set[i] = vs.Set[i-1]
	}
	vs.Set[0] = NewVotes(vs.x)
	vs.base++
}

func (vs *VotesSet) Advance(bvs *VotesSet) (lockedView, committedView types.View) {
	// TODO add duplicate remove, because one node can appear twice in k phase
	cnt := 0
	lockedView = -1
	committedView = -1
	for i := 0; i < vs.k; i++ {
		vs.Set[i].Appends(bvs.Set[i])
		cnt += vs.Set[i].Length()
		if cnt > vs.n*2/3 && lockedView == -1 {
			lockedView = types.View(i)
		}
	}
	if lockedView == -1 {
		return lockedView, committedView
	}
	cnt = 0
	for i := int(lockedView) + 1; i < int(lockedView)+1+vs.k; i++ {
		cnt += vs.Set[i].Length()
		if cnt > vs.n*2/3 && committedView == -1 {
			committedView = types.View(i)
		}
	}
	lockedView = vs.base - lockedView
	if committedView != -1 {
		committedView = vs.base - committedView
	}
	return lockedView, committedView
}

// Advance2 find locked and committed view without optimistic
func (vs *VotesSet) Advance2(bvs *VotesSet) (lockedView, committedView types.View) {
	// TODO add duplicate remove, because one node can appear twice in k phase
	cnt := 0
	lockedView = -1
	committedView = -1
	for i := 0; i < vs.k; i++ {
		vs.Set[i].Appends(bvs.Set[i])
		cnt += vs.Set[i].Length()
	}
	if cnt > vs.n*2/3 {
		lockedView = vs.base - types.View(vs.k-1)
	} else {
		return lockedView, committedView
	}

	cnt = 0
	for i := vs.k; i < vs.k*2; i++ {
		cnt += vs.Set[i].Length()
	}
	if cnt > vs.n*2/3 {
		committedView = vs.base - types.View(vs.k*2-1)
	}
	return lockedView, committedView
}

func (vs *VotesSet) GetBase() types.View {
	return vs.base
}

type Quorum struct {
	total int
	votes map[crypto.Identifier]map[identity.NodeID]*Vote
}

func MakeVote(slot types.Slot, voter identity.NodeID, id crypto.Identifier) *Vote {
	aggSig := bls.GetSigManager(voter.Node()).Sign(id)
	aggVoteMap := NewAggVoteMapFromSig(slot, aggSig)
	return &Vote{
		Slot:       slot,
		Voter:      voter,
		BlockID:    id,
		AggVoteMap: aggVoteMap,
	}
}

func (vote *Vote) Verify() bool {
	if config.GetConfig().QuickVerify {
		return true
	}
	avm := vote.AggVoteMap
	manager := bls.GetSigManager(vote.Voter.Node())
	for _, sig := range avm.Votes {
		if !manager.Verify(sig) {
			return false
		}
	}
	return true
}

func NewQuorum(total int) *Quorum {
	return &Quorum{
		total: total,
		votes: make(map[crypto.Identifier]map[identity.NodeID]*Vote),
	}
}

// Add adds id to quorum ack records
func (q *Quorum) Add(vote *Vote) (bool, *QC) {
	if q.superMajority(vote.BlockID) {
		return false, nil
	}
	_, exist := q.votes[vote.BlockID]
	if !exist {
		//	first time of receiving the vote for this block
		q.votes[vote.BlockID] = make(map[identity.NodeID]*Vote)
	}
	q.votes[vote.BlockID][vote.Voter] = vote
	if q.superMajority(vote.BlockID) {
		qc := &QC{
			Slot:    vote.Slot,
			BlockID: vote.BlockID,
			BLSSig:  q.getBLSSig(vote.BlockID, vote.Slot),
		}
		return true, qc
	}
	return false, nil
}

// Super majority quorum satisfied
func (q *Quorum) superMajority(blockID crypto.Identifier) bool {
	return q.size(blockID) > q.total*2/3
}

// Size returns ack size for the block
func (q *Quorum) size(blockID crypto.Identifier) int {
	return len(q.votes[blockID])
}

func (q *Quorum) getSigs(blockID crypto.Identifier) (crypto.AggSig, []identity.NodeID, error) {
	var sigs crypto.AggSig
	var signers []identity.NodeID
	_, exists := q.votes[blockID]
	if !exists {
		return nil, nil, fmt.Errorf("sigs does not exist, id: %v", blockID)
	}
	for _, vote := range q.votes[blockID] {
		sigs = append(sigs, vote.Signature)
		signers = append(signers, vote.Voter)
	}

	return sigs, signers, nil
}

func (q *Quorum) getBLSSig(blockID crypto.Identifier, slot types.Slot) *bls.AggSig {
	sigs := make([]*bls.AggSig, 0, len(q.votes[blockID]))
	for _, vote := range q.votes[blockID] {
		sigs = append(sigs, vote.AggVoteMap.Votes[slot])
	}
	return bls.MergeAggSig(sigs)
}
