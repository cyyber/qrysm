package client

import (
	"context"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/pkg/errors"
	logTest "github.com/sirupsen/logrus/hooks/test"
	"github.com/theQRL/qrysm/async/event"
	fieldparams "github.com/theQRL/qrysm/config/fieldparams"
	"github.com/theQRL/qrysm/config/params"
	"github.com/theQRL/qrysm/consensus-types/primitives"
	"github.com/theQRL/qrysm/encoding/bytesutil"
	qrysmpb "github.com/theQRL/qrysm/proto/qrysm/v1alpha1"
	"github.com/theQRL/qrysm/testing/require"
	"github.com/theQRL/qrysm/time/slots"
	"github.com/theQRL/qrysm/validator/client/iface"
	"go.opencensus.io/trace"
)

const (
	testDutyAwareShutdownSlotDuration  = time.Second
	testDutyAwareShutdownRestartBudget = 100 * time.Millisecond
	testDutyAwareShutdownMaxWait       = 2 * testDutyAwareShutdownSlotDuration
)

// setupDutyAwareShutdownTest uses short slots, and returns a tracker and a genesis time
// such that the current time is `offset` into a slot.
func setupDutyAwareShutdownTest(t *testing.T, offset time.Duration) (*dutyAwareShutdownTracker, uint64) {
	params.SetupTestConfigCleanup(t)
	cfg := params.BeaconConfig().Copy()
	cfg.SecondsPerSlot = uint64(testDutyAwareShutdownSlotDuration / time.Second)
	params.OverrideBeaconConfig(cfg)

	tracker := newDutyAwareShutdownTracker()
	tracker.restartBudget = testDutyAwareShutdownRestartBudget
	tracker.maxWait = testDutyAwareShutdownMaxWait

	genesis := uint64(time.Now().Add(-10 * testDutyAwareShutdownSlotDuration).Unix())
	time.Sleep(offset)
	return tracker, genesis
}

// slotStart returns the start time of the slot.
func slotStart(t *testing.T, genesis uint64, slot primitives.Slot) time.Time {
	start, err := slots.ToTime(genesis, slot)
	require.NoError(t, err)

	return start
}

// everySlot reports a rewarded duty at every slot.
func everySlot(primitives.Slot) bool { return true }

// waitAsync runs the tracker wait in a goroutine, and returns a channel
// receiving the time at which the wait returned.
func waitAsync(ctx context.Context, tracker *dutyAwareShutdownTracker) <-chan time.Time {
	returned := make(chan time.Time, 1)
	go func() {
		tracker.wait(ctx)
		returned <- time.Now()
	}()

	return returned
}

func receive(t *testing.T, returned <-chan time.Time) time.Time {
	select {
	case at := <-returned:
		return at
	case <-time.After(5 * testDutyAwareShutdownSlotDuration):
		t.Fatal("wait did not return")
		return time.Time{}
	}
}

func TestDutyAwareShutdownTrackerWait(t *testing.T) {
	// Qrysm uses whole Unix seconds for genesis. Start each case on a
	// second boundary and advance the test clock to the requested offset.
	run := func(name string, f func(*testing.T)) {
		t.Run(name, func(t *testing.T) { synctest.Test(t, f) })
	}

	run("nil tracker", func(t *testing.T) {
		var tracker *dutyAwareShutdownTracker
		tracker.start(uint64(time.Now().Unix()), everySlot)
		tracker.stop()
		tracker.wait(t.Context())
	})

	run("runner inactive", func(t *testing.T) {
		tracker, _ := setupDutyAwareShutdownTest(t, 0)

		start := time.Now()
		tracker.wait(t.Context())
		require.Equal(t, true, time.Since(start) < testDutyAwareShutdownSlotDuration/10)
	})

	run("done before cutoff", func(t *testing.T) {
		hook := logTest.NewGlobal()
		tracker, genesis := setupDutyAwareShutdownTest(t, 50*time.Millisecond)
		tracker.start(genesis, everySlot)
		slot := slots.CurrentSlot(genesis)

		returned := waitAsync(t.Context(), tracker)

		// Not done yet.
		select {
		case <-returned:
			t.Fatal("wait returned before the duties were done")
		case <-time.After(50 * time.Millisecond):
		}

		tracker.markDone(slot)
		at := receive(t, returned)

		require.Equal(t, slot, slots.Duration(time.Unix(int64(genesis), 0), at))
		require.Equal(t, true, at.Before(slotStart(t, genesis, slot+1).Add(-testDutyAwareShutdownRestartBudget)))
		require.LogsContain(t, hook, "Waiting for the rewarded duties of the slot")
	})

	run("already done", func(t *testing.T) {
		tracker, genesis := setupDutyAwareShutdownTest(t, 50*time.Millisecond)
		tracker.start(genesis, everySlot)
		slot := slots.CurrentSlot(genesis)
		tracker.markDone(slot)

		at := receive(t, waitAsync(t.Context(), tracker))
		require.Equal(t, slot, slots.Duration(time.Unix(int64(genesis), 0), at))
	})

	run("done after cutoff", func(t *testing.T) {
		tracker, genesis := setupDutyAwareShutdownTest(t, 50*time.Millisecond)
		tracker.start(genesis, everySlot)
		slot := slots.CurrentSlot(genesis)

		returned := waitAsync(t.Context(), tracker)

		// The duties of the current slot are done after the cutoff.
		cutoff := slotStart(t, genesis, slot+1).Add(-testDutyAwareShutdownRestartBudget)
		time.Sleep(time.Until(cutoff.Add(testDutyAwareShutdownRestartBudget / 2)))
		tracker.markDone(slot)

		select {
		case <-returned:
			t.Fatal("wait returned after the cutoff")
		case <-time.After(testDutyAwareShutdownRestartBudget):
		}

		// The duties of the next slot are done before the cutoff.
		time.Sleep(time.Until(slotStart(t, genesis, slot+1).Add(50 * time.Millisecond)))
		tracker.markDone(slot + 1)

		at := receive(t, returned)
		require.Equal(t, slot+1, slots.Duration(time.Unix(int64(genesis), 0), at))
	})

	run("requested after cutoff", func(t *testing.T) {
		hook := logTest.NewGlobal()
		tracker, genesis := setupDutyAwareShutdownTest(t, testDutyAwareShutdownSlotDuration-testDutyAwareShutdownRestartBudget/2)
		tracker.start(genesis, everySlot)
		slot := slots.CurrentSlot(genesis)
		tracker.markDone(slot)

		returned := waitAsync(t.Context(), tracker)

		select {
		case <-returned:
			t.Fatal("wait returned after the cutoff")
		case <-time.After(testDutyAwareShutdownRestartBudget):
		}

		tracker.markDone(slot + 1)
		at := receive(t, returned)
		require.Equal(t, slot+1, slots.Duration(time.Unix(int64(genesis), 0), at))

		// The wait for the rewarded duties of the next slot is logged only once.
		require.LogsContain(t, hook, "Too late in the slot to restart before the next one")
		require.LogsDoNotContain(t, hook, "Waiting for the rewarded duties of the slot")
	})

	run("mainnet waits for the next slot's attestation", func(t *testing.T) {
		params.SetupTestConfigCleanup(t)
		params.OverrideBeaconConfig(params.MainnetConfig().Copy())
		tracker := newDutyAwareShutdownTracker()
		genesis := uint64(time.Now().Unix())
		tracker.start(genesis, everySlot)
		tracker.markDone(0)

		// Stop two seconds before the slot boundary with no early block.
		time.Sleep(58 * time.Second)
		start := time.Now()
		returned := waitAsync(t.Context(), tracker)
		time.Sleep(2 * time.Second)
		v := &validator{genesisTime: genesis, blockFeed: new(event.Feed)}
		v.waitOneThirdOrValidBlock(t.Context(), 1)
		time.Sleep(time.Second) // Sign and submit.
		tracker.markDone(1)
		require.Equal(t, 23*time.Second, receive(t, returned).Sub(start))
	})

	run("timeout follows the configured slot length", func(t *testing.T) {
		params.SetupTestConfigCleanup(t)
		checkTimeout := func(secondsPerSlot uint64, want time.Duration) {
			t.Helper()
			cfg := params.BeaconConfig().Copy()
			cfg.SecondsPerSlot = secondsPerSlot
			params.OverrideBeaconConfig(cfg)
			tracker := newDutyAwareShutdownTracker()
			start := time.Now()
			tracker.start(uint64(start.Unix()), everySlot)
			tracker.wait(t.Context())
			require.Equal(t, want, time.Since(start))
		}
		checkTimeout(60, 25*time.Second)
		checkTimeout(5, 8*time.Second)
	})

	run("current slot without rewarded duty", func(t *testing.T) {
		tracker, genesis := setupDutyAwareShutdownTest(t, 50*time.Millisecond)
		slot := slots.CurrentSlot(genesis)
		tracker.start(genesis, func(s primitives.Slot) bool { return s != slot })

		// The slot is not marked as done.
		at := receive(t, waitAsync(t.Context(), tracker))
		require.Equal(t, slot, slots.Duration(time.Unix(int64(genesis), 0), at))
	})

	run("requested after cutoff, next slot without rewarded duty", func(t *testing.T) {
		tracker, genesis := setupDutyAwareShutdownTest(t, testDutyAwareShutdownSlotDuration-testDutyAwareShutdownRestartBudget/2)
		slot := slots.CurrentSlot(genesis)
		tracker.start(genesis, func(s primitives.Slot) bool { return s != slot+1 })
		tracker.markDone(slot)

		at := receive(t, waitAsync(t.Context(), tracker))
		require.Equal(t, slot, slots.Duration(time.Unix(int64(genesis), 0), at))
	})

	run("give up", func(t *testing.T) {
		tracker, genesis := setupDutyAwareShutdownTest(t, 50*time.Millisecond)
		tracker.start(genesis, everySlot)

		start := time.Now()
		at := receive(t, waitAsync(t.Context(), tracker))

		elapsed := at.Sub(start)
		require.Equal(t, true, elapsed >= testDutyAwareShutdownMaxWait)
		require.Equal(t, true, elapsed < testDutyAwareShutdownMaxWait+testDutyAwareShutdownSlotDuration/2)
	})

	run("context canceled", func(t *testing.T) {
		tracker, genesis := setupDutyAwareShutdownTest(t, 50*time.Millisecond)
		tracker.start(genesis, everySlot)

		ctx, cancel := context.WithCancel(t.Context())
		returned := waitAsync(ctx, tracker)
		cancel()

		at := receive(t, returned)
		require.Equal(t, slots.CurrentSlot(genesis), slots.Duration(time.Unix(int64(genesis), 0), at))
	})

	run("runner stops", func(t *testing.T) {
		tracker, genesis := setupDutyAwareShutdownTest(t, 50*time.Millisecond)
		tracker.start(genesis, everySlot)

		returned := waitAsync(t.Context(), tracker)
		tracker.stop()

		at := receive(t, returned)
		require.Equal(t, slots.CurrentSlot(genesis), slots.Duration(time.Unix(int64(genesis), 0), at))
	})
}

func TestDutyAwareShutdownTrackerMarkDone(t *testing.T) {
	t.Run("nil tracker", func(t *testing.T) {
		var tracker *dutyAwareShutdownTracker
		tracker.markDone(1)
	})

	t.Run("prunes old slots", func(t *testing.T) {
		tracker := newDutyAwareShutdownTracker()
		for slot := range primitives.Slot(10) {
			tracker.markDone(slot)
		}

		require.Equal(t, 2, len(tracker.done))
	})
}

func TestHasRewardedDutyAt(t *testing.T) {
	// The duties are for epoch 0.
	const (
		attesterSlot = primitives.Slot(3)
		proposerSlot = primitives.Slot(5)
		otherSlot    = primitives.Slot(6)
	)
	epochEnd := params.BeaconConfig().SlotsPerEpoch - 1

	attester := &qrysmpb.DutiesResponse_Duty{PublicKey: []byte{1}, ValidatorIndex: 1, AttesterSlot: attesterSlot, ProposerSlots: []primitives.Slot{proposerSlot}}
	syncMember := &qrysmpb.DutiesResponse_Duty{PublicKey: []byte{2}, ValidatorIndex: 2, AttesterSlot: attesterSlot, IsSyncCommittee: true}

	testDuties := func(duty *qrysmpb.DutiesResponse_Duty) *qrysmpb.DutiesResponse {
		return &qrysmpb.DutiesResponse{
			CurrentEpochDuties: []*qrysmpb.DutiesResponse_Duty{duty},
			NextEpochDuties:    []*qrysmpb.DutiesResponse_Duty{{ValidatorIndex: duty.ValidatorIndex}},
		}
	}

	t.Run("not initialized", func(t *testing.T) {
		v := &validator{}
		require.Equal(t, true, v.hasRewardedDutyAt(otherSlot))
	})

	t.Run("other epoch", func(t *testing.T) {
		v := &validator{duties: testDuties(attester)}
		require.Equal(t, true, v.hasRewardedDutyAt(epochEnd+1))
	})

	t.Run("attestation", func(t *testing.T) {
		v := &validator{duties: testDuties(attester)}
		require.Equal(t, true, v.hasRewardedDutyAt(attesterSlot))
	})

	t.Run("block proposal", func(t *testing.T) {
		v := &validator{duties: testDuties(attester)}
		require.Equal(t, true, v.hasRewardedDutyAt(proposerSlot))
	})

	t.Run("no duty", func(t *testing.T) {
		v := &validator{duties: testDuties(attester)}
		require.Equal(t, false, v.hasRewardedDutyAt(otherSlot))
	})

	t.Run("sync committee", func(t *testing.T) {
		v := &validator{duties: testDuties(syncMember)}
		require.Equal(t, true, v.hasRewardedDutyAt(otherSlot))
	})

	t.Run("sync committee, last slot of the epoch", func(t *testing.T) {
		// The current sync committee does not produce messages at the last slot of the epoch.
		v := &validator{duties: testDuties(syncMember)}
		require.Equal(t, false, v.hasRewardedDutyAt(epochEnd))
	})

	t.Run("next sync committee, last slot of the epoch", func(t *testing.T) {
		v := &validator{duties: testDuties(attester)}
		v.duties.NextEpochDuties[0].IsSyncCommittee = true
		require.Equal(t, true, v.hasRewardedDutyAt(epochEnd))
	})
}

func TestIsRewardedRole(t *testing.T) {
	tests := []struct {
		name     string
		role     iface.ValidatorRole
		expected bool
	}{
		{name: "attester", role: iface.RoleAttester, expected: true},
		{name: "proposer", role: iface.RoleProposer, expected: true},
		{name: "sync committee", role: iface.RoleSyncCommittee, expected: true},
		{name: "aggregator", role: iface.RoleAggregator, expected: false},
		{name: "sync committee aggregator", role: iface.RoleSyncCommitteeAggregator, expected: false},
		{name: "unknown", role: iface.RoleUnknown, expected: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.expected, isRewardedRole(tt.role))
		})
	}
}

func TestPerformRoles_MarksDutyAwareShutdownDone(t *testing.T) {
	const slot = primitives.Slot(1)

	tests := []struct {
		waitedFor    bool
		role         iface.ValidatorRole
		blockingCall func(m *mocks) *gomock.Call
		name         string
	}{
		{
			name: "attester",
			role: iface.RoleAttester,
			blockingCall: func(m *mocks) *gomock.Call {
				return m.validatorClient.EXPECT().GetAttestationData(gomock.Any(), gomock.Any())
			},
			waitedFor: true,
		},
		{
			name: "sync committee",
			role: iface.RoleSyncCommittee,
			blockingCall: func(m *mocks) *gomock.Call {
				return m.validatorClient.EXPECT().GetSyncMessageBlockRoot(gomock.Any(), gomock.Any())
			},
			waitedFor: true,
		},
		{
			name: "sync committee aggregator",
			role: iface.RoleSyncCommitteeAggregator,
			blockingCall: func(m *mocks) *gomock.Call {
				return m.validatorClient.EXPECT().GetSyncSubcommitteeIndex(gomock.Any(), gomock.Any())
			},
			waitedFor: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v, m, validatorKey, finish := setup(t)
			defer finish()
			v.dutyAwareShutdown = newDutyAwareShutdownTracker()
			pubKey := bytesutil.ToBytes2592(validatorKey.PublicKey().Marshal())
			v.duties = &qrysmpb.DutiesResponse{CurrentEpochDuties: []*qrysmpb.DutiesResponse_Duty{{
				PublicKey:      pubKey[:],
				ValidatorIndex: 1,
				Committee:      []primitives.ValidatorIndex{1},
			}}}

			// The duty blocks until released.
			release := make(chan struct{})
			tt.blockingCall(m).DoAndReturn(func(context.Context, any) (any, error) {
				<-release
				return nil, errors.New("stop")
			}).Times(1)

			var wg sync.WaitGroup
			slotCtx, cancel := context.WithCancel(t.Context())
			defer cancel()
			_, span := trace.StartSpan(slotCtx, "test.performRoles")
			performRoles(slotCtx, map[[fieldparams.MLDSA87PubkeyLength]byte][]iface.ValidatorRole{pubKey: {tt.role}}, v, slot, &wg, span, cancel)

			done := v.dutyAwareShutdown.doneChan(slot)
			if tt.waitedFor {
				select {
				case <-done:
					t.Fatal("slot marked as done while a rewarded duty is in progress")
				case <-time.After(100 * time.Millisecond):
				}
			} else {
				select {
				case <-done:
				case <-time.After(time.Second):
					t.Fatal("slot not marked as done while only a non rewarded duty is in progress")
				}
			}

			close(release)
			wg.Wait()
			select {
			case <-done:
			case <-time.After(time.Second):
				t.Fatal("slot not marked as done")
			}

			// Wait for the logging goroutine, which reads the beacon config, before the config is reset.
			<-slotCtx.Done()
		})
	}
}
