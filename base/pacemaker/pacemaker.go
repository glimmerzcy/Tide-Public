package pacemaker

import (
	"sync"
	"time"

	"github.com/glimmerzcy/tide/base/config"
	"github.com/glimmerzcy/tide/base/types"
)

type Pacemaker struct {
	mu sync.Mutex

	curSlot           types.Slot
	newViewChan       chan types.View
	timeoutController *TimeoutController
	Timer             *SlotTimer
	EventManager      *EventManager
}

func NewPacemaker(n int) *Pacemaker {
	pm := new(Pacemaker)
	pm.newViewChan = make(chan types.View, 100)
	pm.timeoutController = NewTimeoutController(n)
	pm.Timer = NewSlotTimer(time.Duration(config.GetConfig().Timeout) * time.Millisecond)
	pm.EventManager = NewEventManager(time.Duration(config.GetConfig().EventTimeout) * time.Millisecond)
	return pm
}

func (p *Pacemaker) ProcessRemoteTmo(tmo *TMO) (bool, *TC) {
	if tmo.View <= p.curSlot.View {
		return false, nil
	}
	return p.timeoutController.AddTmo(tmo)
	//	TODO delete outdated tmo
}

func (p *Pacemaker) AdvanceSlot(slot types.Slot) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !slot.After(p.curSlot) {
		return
	}
	p.curSlot = slot
	p.Timer.Start(p.curSlot)
}

func (p *Pacemaker) EnteringViewEvent() chan types.View {
	return p.newViewChan
}

func (p *Pacemaker) GetCurView() types.View {
	return p.GetCurSlot().View
}

func (p *Pacemaker) GetCurSlot() types.Slot {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.curSlot
}

func (p *Pacemaker) GetTimerForView() time.Duration {
	return time.Duration(config.GetConfig().Timeout) * time.Millisecond
}
