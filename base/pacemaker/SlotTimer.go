package pacemaker

import (
	"sync"
	"time"

	"github.com/glimmerzcy/tide/base/types"
)

// SlotTimer 为每个 slot 管理超时事件。
type SlotTimer struct {
	mu      sync.Mutex
	timeout time.Duration
	timer   *time.Timer
	curSlot types.Slot
	ch      chan types.Slot
}

// NewSlotTimer 创建一个新的 SlotTimer，固定超时时间。
func NewSlotTimer(timeout time.Duration) *SlotTimer {
	st := &SlotTimer{
		timeout: timeout,
		ch:      make(chan types.Slot, 8), // 缓冲区防止阻塞
	}
	st.timer = time.NewTimer(st.timeout)
	go st.watch()

	return st
}

// watch 负责在超时后发出通知。
func (st *SlotTimer) watch() {
	for {
		<-st.timer.C
		st.mu.Lock()
		select {
		case st.ch <- st.curSlot:
		default:
		}
		// TODO 不需要重设计时器吧
		st.timer.Reset(st.timeout)
		st.mu.Unlock()
	}
}

func (st *SlotTimer) TimeoutChan() <-chan types.Slot {
	return st.ch
}

func (st *SlotTimer) Start(slot types.Slot) {
	st.mu.Lock()
	defer st.mu.Unlock()

	st.curSlot = slot
	if !st.timer.Stop() {
		select {
		case <-st.timer.C:
		default:
		}
	}
	st.timer.Reset(st.timeout)
}
