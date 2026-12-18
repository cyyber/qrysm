package client

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/theQRL/qrysm/async/event"
	fieldparams "github.com/theQRL/qrysm/config/fieldparams"
	"github.com/theQRL/qrysm/config/params"
	"github.com/theQRL/qrysm/consensus-types/primitives"
	qrysmpb "github.com/theQRL/qrysm/proto/qrysm/v1alpha1"
	"github.com/theQRL/qrysm/testing/require"
	"github.com/theQRL/qrysm/time/slots"
	"github.com/theQRL/qrysm/validator/client/iface"
	"github.com/theQRL/qrysm/validator/client/testutil"
)

func useShutdownSlots(t *testing.T, seconds uint64) {
	params.SetupTestConfigCleanup(t)
	cfg := params.BeaconConfig().Copy()
	cfg.SecondsPerSlot = seconds
	params.OverrideBeaconConfig(cfg)
}

func waitForShutdown(ctx context.Context, svc *ValidatorService) <-chan struct{} {
	done := make(chan struct{})
	go func() {
		svc.WaitForDutyAwareShutdown(ctx)
		close(done)
	}()
	return done
}

func checkShutdown(t *testing.T, done <-chan struct{}, want bool) {
	t.Helper()
	synctest.Wait()
	select {
	case <-done:
		require.Equal(t, true, want, "shutdown returned early")
	default:
		require.Equal(t, false, want, "shutdown still waiting")
	}
}

func TestDutyAwareShutdownWindow(t *testing.T) {
	for _, tc := range []struct {
		name     string
		seconds  uint64
		offset   time.Duration
		nextDuty bool
		waitNext bool
	}{
		{"devnet at quarter slot cutoff", 5, 3750 * time.Millisecond, true, false},
		{"devnet after cutoff", 5, 3751 * time.Millisecond, true, true},
		{"no next duty", 5, 4900 * time.Millisecond, false, false},
		{"mainnet at three second cutoff", 60, 57 * time.Second, true, false},
		{"mainnet after cutoff", 60, 58 * time.Second, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			useShutdownSlots(t, tc.seconds)
			synctest.Test(t, func(t *testing.T) {
				svc := new(ValidatorService)
				svc.shutdown.hasRewardedDuty = func(s primitives.Slot) bool { return s == 1 || tc.nextDuty }
				genesis := uint64(time.Now().Unix()) - tc.seconds
				tracker := svc.shutdown.start(genesis)
				defer tracker.stop()
				time.Sleep(tc.offset)
				tracker.markDone(1)
				done := waitForShutdown(t.Context(), svc)
				checkShutdown(t, done, !tc.waitNext)
				if tc.waitNext {
					time.Sleep(time.Until(slots.StartTime(genesis, 2)))
					checkShutdown(t, done, false)
					tracker.markDone(2)
					checkShutdown(t, done, true)
				}
			})
		})
	}
}

func TestDutyAwareShutdownDeadlineSpansSlots(t *testing.T) {
	useShutdownSlots(t, 5)
	synctest.Test(t, func(t *testing.T) {
		svc := new(ValidatorService)
		svc.shutdown.hasRewardedDuty = func(primitives.Slot) bool { return true }
		tracker := svc.shutdown.start(uint64(time.Now().Unix()) - 5)
		defer tracker.stop()
		done := waitForShutdown(t.Context(), svc)
		checkShutdown(t, done, false)
		// The first proposal finishes too late to restart before slot 2.
		time.Sleep(4 * time.Second)
		tracker.markDone(1)
		checkShutdown(t, done, false)
		time.Sleep(3 * time.Second)
		checkShutdown(t, done, false)
		// Waiting for the next slot must not reset the original 8s limit.
		time.Sleep(time.Second)
		checkShutdown(t, done, true)
	})
}

func TestDutyAwareShutdownLifecycle(t *testing.T) {
	useShutdownSlots(t, 5)
	synctest.Test(t, func(t *testing.T) {
		svc := new(ValidatorService)
		checkShutdown(t, waitForShutdown(t.Context(), svc), true)
		svc.shutdown.hasRewardedDuty = func(s primitives.Slot) bool { return s != 1 }
		genesis := uint64(time.Now().Unix()) - 5
		first := svc.shutdown.start(genesis)
		checkShutdown(t, waitForShutdown(t.Context(), svc), true) // No current duty.
		time.Sleep(4 * time.Second)
		done := waitForShutdown(t.Context(), svc)
		checkShutdown(t, done, false)
		first.stop()
		checkShutdown(t, done, true)

		time.Sleep(time.Second)
		second := svc.shutdown.start(genesis)
		defer second.stop()
		ctx, cancel := context.WithCancel(t.Context())
		done = waitForShutdown(ctx, svc)
		first.markDone(2) // Late worker from the old run.
		checkShutdown(t, done, false)
		cancel()
		checkShutdown(t, done, true)

		for s := primitives.Slot(2); s < 100; s++ {
			second.markDone(s)
		}
		require.Equal(t, 2, len(second.done))
	})
}

func TestHasRewardedDutyAt(t *testing.T) {
	v := new(validator)
	require.Equal(t, true, v.hasRewardedDutyAt(2))
	end := params.BeaconConfig().SlotsPerEpoch - 1
	duty := &qrysmpb.DutiesResponse_Duty{AttesterSlot: 1, ProposerSlots: []primitives.Slot{2, 3}}
	next := new(qrysmpb.DutiesResponse_Duty)
	v.duties = &qrysmpb.DutiesResponse{
		CurrentEpochDuties: []*qrysmpb.DutiesResponse_Duty{nil, duty},
		NextEpochDuties:    []*qrysmpb.DutiesResponse_Duty{nil, next},
	}
	require.Equal(t, true, v.hasRewardedDutyAt(1))
	require.Equal(t, true, v.hasRewardedDutyAt(3))
	require.Equal(t, false, v.hasRewardedDutyAt(4))
	require.Equal(t, true, v.hasRewardedDutyAt(end+1))
	duty.IsSyncCommittee = true
	require.Equal(t, true, v.hasRewardedDutyAt(4))
	require.Equal(t, false, v.hasRewardedDutyAt(end))
	next.IsSyncCommittee = true
	require.Equal(t, true, v.hasRewardedDutyAt(end))
	v.duties.NextEpochDuties = nil
	require.Equal(t, true, v.hasRewardedDutyAt(end))
	v.dutiesLock.Lock()
	defer v.dutiesLock.Unlock()
	require.Equal(t, true, v.hasRewardedDutyAt(end))
}

type shutdownValidator struct {
	*testutil.FakeValidator
	proposal chan context.Context
	release  chan struct{}
}

func (v *shutdownValidator) SlotDeadline(slot primitives.Slot) time.Time {
	return slots.StartTime(v.GenesisT, slot+1)
}

func (v *shutdownValidator) ProposeBlock(ctx context.Context, _ primitives.Slot, _ [fieldparams.MLDSA87PubkeyLength]byte) {
	v.proposal <- ctx
	select {
	case <-v.release:
	case <-ctx.Done():
	}
}

func (v *shutdownValidator) SubmitAggregateAndProof(ctx context.Context, _ primitives.Slot, _ [fieldparams.MLDSA87PubkeyLength]byte) {
	<-ctx.Done()
}

// Reproduce an interrupt while the proposer is waiting for its beacon RPC.
// Closing the service must wait for the proposal, but not for an aggregation.
func TestDutyAwareShutdownDuringProposal(t *testing.T) {
	useShutdownSlots(t, 5)
	synctest.Test(t, func(t *testing.T) {
		ticks := make(chan primitives.Slot)
		v := &shutdownValidator{
			FakeValidator: &testutil.FakeValidator{
				GenesisT:    uint64(time.Now().Unix()) - 32*5,
				Km:          &mockKeymanager{accountsChangedFeed: &event.Feed{}},
				NextSlotRet: ticks,
				RolesAtRet:  []iface.ValidatorRole{iface.RoleProposer, iface.RoleAggregator},
			},
			proposal: make(chan context.Context),
			release:  make(chan struct{}),
		}
		svc := new(ValidatorService)
		svc.shutdown.hasRewardedDuty = func(slot primitives.Slot) bool { return slot == 33 }
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		result := make(chan error, 1)
		go func() { result <- run(ctx, v, &svc.shutdown) }()
		synctest.Wait()
		time.Sleep(5 * time.Second)
		ticks <- 33
		rpc := <-v.proposal
		done := waitForShutdown(ctx, svc)
		checkShutdown(t, done, false)
		time.Sleep(100 * time.Millisecond)
		require.NoError(t, rpc.Err())
		close(v.release)
		checkShutdown(t, done, true)
		require.NoError(t, rpc.Err())
		cancel()
		require.NoError(t, <-result)
		checkShutdown(t, rpc.Done(), true)
	})
}

func TestIsRewardedRole(t *testing.T) {
	for _, role := range []iface.ValidatorRole{iface.RoleAttester, iface.RoleProposer, iface.RoleSyncCommittee} {
		require.Equal(t, true, isRewardedRole(role))
	}
	for _, role := range []iface.ValidatorRole{iface.RoleUnknown, iface.RoleAggregator, iface.RoleSyncCommitteeAggregator} {
		require.Equal(t, false, isRewardedRole(role))
	}
}
