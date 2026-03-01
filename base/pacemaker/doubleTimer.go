package pacemaker

import (
	"github.com/glimmerzcy/tide/base/types"
	"sync"
	"time"
)

// DTTMO means DoubleTimer Time Out
type DTTMO struct {
	View types.View
}

type DoubleTimer struct {
	base       time.Duration
	timeout    time.Duration
	curView    types.View
	startTime  time.Time
	tmoHandler func(msg interface{})
	mu         sync.Mutex

	newViewChan      chan types.View
	timeoutViewChan  chan types.View
	timeoutEventChan chan int

	isTiming bool
}

func NewDoubleTimer(base time.Duration, tmoHandler func(msg interface{}), start bool) *DoubleTimer {
	t := &DoubleTimer{
		base:      base,
		timeout:   base,
		curView:   0,
		startTime: time.Now(),

		newViewChan:      make(chan types.View, 100),
		timeoutViewChan:  make(chan types.View, 100),
		timeoutEventChan: make(chan int, 100),
		isTiming:         !start,

		tmoHandler: tmoHandler,
	}
	go t.listen()
	return t
}

func (t *DoubleTimer) AdvanceView(view types.View) {
	t.newViewChan <- view
}

func (t *DoubleTimer) DoubleTimeOut() {
	t.timeoutEventChan <- 1
}

func (t *DoubleTimer) BackOffTimeOut() {
	t.timeoutEventChan <- 2
}

func (t *DoubleTimer) AddOneTimeOut() {
	t.timeoutEventChan <- 3
}

func (t *DoubleTimer) GetTimeOut() time.Duration {
	return t.timeout
}

func (t *DoubleTimer) wait(view types.View, ddl time.Time) {
	for {
		now := time.Now()
		if now.After(ddl) {
			t.timeoutViewChan <- view
			return
		}
	}
}

func (t *DoubleTimer) startWait() {
	t.isTiming = true
	go t.wait(t.curView, t.startTime.Add(t.timeout))
}

func (t *DoubleTimer) listen() {
	time.Sleep(time.Second / 8)
	for {
		select {
		case view := <-t.newViewChan:
			if view >= t.curView {
				t.curView = view + 1
				t.startTime = time.Now()
				if !t.isTiming {
					t.startWait()
				}
			}
		case view := <-t.timeoutViewChan:
			t.isTiming = false
			if view == t.curView {
				t.tmoHandler(DTTMO{View: t.curView})
			} else {
				t.startWait()
			}
		case event := <-t.timeoutEventChan:
			switch event {
			case 1:
				t.timeout = t.timeout * 2
			case 2:
				if t.timeout > t.base {
					t.timeout = t.timeout - t.base
				}
			case 3:
				t.timeout = t.timeout + t.base
			}
		}
	}
}
