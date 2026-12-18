package client

import (
	"context"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/theQRL/qrysm/consensus-types/primitives"
	"github.com/theQRL/qrysm/time/slots"
)

// As in Prysm #17616, leave time for the process to exit before Docker's
// default 10s grace period expires.
const dutyAwareShutdownMaxWait = 8 * time.Second

// A recovering runner can start while the previous runner's workers unwind.
// Give each run its own completion channels so late results cannot release a
// waiter for the new run.
type dutyAwareShutdown struct {
	active          atomic.Pointer[dutyTracker]
	hasRewardedDuty func(primitives.Slot) bool
}

type dutyTracker struct {
	shutdown *dutyAwareShutdown
	genesis  uint64
	stopped  chan struct{}

	mu   sync.Mutex
	done map[primitives.Slot]chan struct{}
}

func (s *dutyAwareShutdown) start(genesis uint64) *dutyTracker {
	if s == nil {
		return nil
	}
	t := &dutyTracker{
		shutdown: s,
		genesis:  genesis,
		stopped:  make(chan struct{}),
		done:     make(map[primitives.Slot]chan struct{}),
	}
	s.active.Store(t)
	return t
}

func (t *dutyTracker) stop() {
	if t != nil {
		t.shutdown.active.CompareAndSwap(t, nil)
		close(t.stopped)
	}
}

// doneChan allows a shutdown request to arrive before or after the slot tick.
func (t *dutyTracker) doneChan(slot primitives.Slot) chan struct{} {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.done[slot] == nil {
		t.done[slot] = make(chan struct{})
	}
	return t.done[slot]
}

// markDone is called once per tick, including when assignment or role lookup fails.
func (t *dutyTracker) markDone(slot primitives.Slot) {
	if t == nil {
		return
	}
	close(t.doneChan(slot))
	t.mu.Lock()
	defer t.mu.Unlock()
	for s := range t.done {
		if s+1 < slot {
			delete(t.done, s)
		}
	}
}

func (t *dutyTracker) wait(ctx context.Context) {
	// Preserve Prysm's three-second restart budget on long slots. For short
	// devnet slots use the same fraction as Prysm's 3s out of 12s.
	restartBudget := min(3*time.Second, slots.DivideSlotBy(4))
	giveUp := time.After(dutyAwareShutdownMaxWait)
	for {
		slot := slots.CurrentSlot(t.genesis)
		next := slots.StartTime(t.genesis, slot+1)
		if t.shutdown.hasRewardedDuty(slot) {
			done := t.doneChan(slot)
			select {
			case <-done:
			default:
				log.WithField("slot", slot).Info("Waiting for validator duties to finish. Interrupt again to stop immediately")
				if !waitForShutdownEvent(ctx, done, t.stopped, giveUp) {
					return
				}
			}
		}

		left := time.Until(next)
		if left <= 0 {
			// The previous slot's duties finished after the next slot began.
			continue
		}
		if left >= restartBudget || !t.shutdown.hasRewardedDuty(slot+1) {
			return
		}
		log.WithField("slot", slot+1).Info("Too little time to restart before the next duty. Interrupt again to stop immediately")
		if !waitForShutdownEvent(ctx, time.After(left), t.stopped, giveUp) {
			return
		}
	}
}

// Both the slot boundary and duty completion share a single shutdown deadline.
func waitForShutdownEvent[T any](ctx context.Context, ready <-chan T, stopped <-chan struct{}, giveUp <-chan time.Time) bool {
	select {
	case <-ready:
		return true
	case <-ctx.Done():
	case <-stopped:
	case <-giveUp:
		log.Warn("No restart window found within the shutdown limit")
	}
	return false
}

// hasRewardedDutyAt mirrors RolesAt without performing any RPCs. Unknown
// assignments are treated as possible duties, including across epoch changes.
func (v *validator) hasRewardedDutyAt(slot primitives.Slot) bool {
	// RolesAt may hold a read lock across an RPC while a writer is queued.
	// Never block the shutdown deadline or a second interrupt behind it.
	if !v.dutiesLock.TryRLock() {
		return true
	}
	defer v.dutiesLock.RUnlock()
	if v.duties == nil || v.dutiesEpoch != slots.ToEpoch(slot) {
		return true
	}
	last := slots.IsEpochEnd(slot)
	for i, duty := range v.duties.CurrentEpochDuties {
		if duty == nil {
			continue
		}
		if duty.AttesterSlot == slot || (slot != 0 && slices.Contains(duty.ProposerSlots, slot)) {
			return true
		}
		// The final slot uses the next epoch's sync committee.
		if last {
			if i >= len(v.duties.NextEpochDuties) || v.duties.NextEpochDuties[i] == nil {
				return true
			}
			duty = v.duties.NextEpochDuties[i]
		}
		if duty.IsSyncCommittee {
			return true
		}
	}
	return false
}
