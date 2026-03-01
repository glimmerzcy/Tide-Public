package election

import (
	"github.com/glimmerzcy/tide/base/types"
	"github.com/glimmerzcy/tide/tools/identity"
)

type Election interface {
	IsLeader(id identity.NodeID, view types.View) bool
	FindLeaderFor(view types.View) identity.NodeID
}
