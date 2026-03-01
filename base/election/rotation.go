package election

import (
	"crypto/sha1"
	"encoding/binary"
	"strconv"

	"github.com/glimmerzcy/tide/tools/identity"

	"github.com/glimmerzcy/tide/base/types"
)

type Rotation struct {
	peerNo int
}

func NewRotation(peerNo int) *Rotation {
	return &Rotation{
		peerNo: peerNo,
	}
}

func (r *Rotation) IsLeader(id identity.NodeID, view types.View) bool {
	h := sha1.New()
	h.Write([]byte(strconv.Itoa(int(view) + 1)))
	bs := h.Sum(nil)
	data := binary.BigEndian.Uint64(bs)
	return data%uint64(r.peerNo) == uint64(id.Node()-1)
}

func (r *Rotation) FindLeaderFor(view types.View) identity.NodeID {
	h := sha1.New()
	h.Write([]byte(strconv.Itoa(int(view + 1))))
	bs := h.Sum(nil)
	data := binary.BigEndian.Uint64(bs)
	id := data%uint64(r.peerNo) + 1
	return identity.NewNodeID(int(id))
}
