package pacemaker

import (
	"sync"
	"time"

	"github.com/glimmerzcy/tide/base/types"
	"github.com/glimmerzcy/tide/tools/crypto"
)

type Event struct {
	ID   crypto.Identifier
	Slot types.Slot
}

// EventManager 管理多个事件的独立计时。
type EventManager struct {
	mu        sync.Mutex
	timeout   time.Duration
	timers    map[Event]*time.Timer
	timeoutCh chan Event
}

// NewEventManager 创建一个新的事件管理器。
func NewEventManager(timeout time.Duration) *EventManager {
	em := &EventManager{
		timeout:   timeout,
		timers:    make(map[Event]*time.Timer),
		timeoutCh: make(chan Event, 64), // 缓冲防止阻塞
	}
	return em
}

// Start 启动某个事件的计时。
func (em *EventManager) Start(ev Event) {
	em.mu.Lock()
	defer em.mu.Unlock()

	// 如果该事件已存在，先停止旧计时器。
	if t, ok := em.timers[ev]; ok {
		t.Stop()
		delete(em.timers, ev)
	}

	// 创建一个新的计时器
	timer := time.AfterFunc(em.timeout, func() {
		em.timeoutCh <- ev
		em.mu.Lock()
		delete(em.timers, ev)
		em.mu.Unlock()
	})

	em.timers[ev] = timer
}

// Stop 停止某个事件的计时。
func (em *EventManager) Stop(ev Event) {
	em.mu.Lock()
	defer em.mu.Unlock()

	if t, ok := em.timers[ev]; ok {
		t.Stop()
		delete(em.timers, ev)
	}
}

// TimeoutChan 返回超时事件通道。
func (em *EventManager) TimeoutChan() <-chan Event {
	return em.timeoutCh
}
