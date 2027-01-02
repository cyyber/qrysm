package blockchain

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"testing/synctest"
	"time"

	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/qrysm/beacon-chain/core/feed"
	statefeed "github.com/theQRL/qrysm/beacon-chain/core/feed/state"
	"github.com/theQRL/qrysm/beacon-chain/execution"
	mockExecution "github.com/theQRL/qrysm/beacon-chain/execution/testing"
	executiontypes "github.com/theQRL/qrysm/beacon-chain/execution/types"
	"github.com/theQRL/qrysm/beacon-chain/forkchoice"
	forktypes "github.com/theQRL/qrysm/beacon-chain/forkchoice/types"
	"github.com/theQRL/qrysm/beacon-chain/verification"
	"github.com/theQRL/qrysm/config/features"
	"github.com/theQRL/qrysm/config/params"
	"github.com/theQRL/qrysm/consensus-types/blocks"
	"github.com/theQRL/qrysm/consensus-types/interfaces"
	payloadattribute "github.com/theQRL/qrysm/consensus-types/payload-attribute"
	"github.com/theQRL/qrysm/consensus-types/primitives"
	"github.com/theQRL/qrysm/encoding/bytesutil"
	enginev1 "github.com/theQRL/qrysm/proto/engine/v1"
	"github.com/theQRL/qrysm/testing/assert"
	"github.com/theQRL/qrysm/testing/require"
)

type recordedExecutionCheckpoint struct{ head, safe, finalized [64]byte }
type checkpointRecordingEngine struct {
	*mockExecution.EngineClient
	checkpoints []recordedExecutionCheckpoint
}

func (e *checkpointRecordingEngine) ForkchoiceUpdated(ctx context.Context, fcs *enginev1.ForkchoiceState, attr payloadattribute.Attributer) (*enginev1.PayloadIDBytes, []byte, error) {
	e.checkpoints = append(e.checkpoints, recordedExecutionCheckpoint{
		head: bytesutil.ToBytes64(fcs.HeadBlockHash), safe: bytesutil.ToBytes64(fcs.SafeBlockHash), finalized: bytesutil.ToBytes64(fcs.FinalizedBlockHash),
	})
	return e.EngineClient.ForkchoiceUpdated(ctx, fcs, attr)
}

type replayEngine struct {
	*checkpointRecordingEngine
	canonical map[uint64]*executiontypes.HeaderInfo
	tip       uint64
	onLookup  func()
	lookupErr error
	payloads  int
}

func (e *replayEngine) HeaderByNumber(_ context.Context, n *big.Int) (*executiontypes.HeaderInfo, error) {
	if n == nil {
		return e.canonical[e.tip], nil
	}
	if e.onLookup != nil {
		e.onLookup()
	}
	return e.canonical[n.Uint64()], e.lookupErr
}

func (e *replayEngine) NewPayload(ctx context.Context, p interfaces.ExecutionData, hashes []common.Hash, root *common.Hash) ([]byte, error) {
	e.payloads++
	return e.EngineClient.NewPayload(ctx, p, hashes, root)
}

func testRestartReplay(t *testing.T, run func(*testing.T, *batchExecutionFixture, *replayEngine)) {
	t.Helper()
	f := newBatchExecutionFixture(t, 6)
	f.s.syncComplete = make(chan struct{})
	f.engine.ErrNewPayload = nil
	f.engine.ErrForkchoiceUpdated = nil
	engine := &replayEngine{
		checkpointRecordingEngine: &checkpointRecordingEngine{EngineClient: f.engine},
		canonical:                 make(map[uint64]*executiontypes.HeaderInfo),
		tip:                       5,
	}
	for _, b := range f.blks[:5] {
		p, err := b.Block().Body().Execution()
		require.NoError(t, err)
		engine.canonical[p.BlockNumber()] = &executiontypes.HeaderInfo{
			Number: new(big.Int).SetUint64(p.BlockNumber()),
			Hash:   bytesutil.ToBytes64(p.BlockHash()),
		}
	}
	f.s.cfg.ExecutionEngineCaller = engine
	// Wait for the asynchronous next-slot cache workers before the fixture
	// restores the shared skip-slot cache.
	synctest.Test(t, func(t *testing.T) {
		t.Cleanup(synctest.Wait)
		driftGenesisTime(f.s, 6, 0)
		run(t, f, engine)
	})
}

func TestReceiveBlock_RestartReplayPreservesExecutionHead(t *testing.T) {
	testRestartReplay(t, func(t *testing.T, f *batchExecutionFixture, engine *replayEngine) {
		// The beacon node resumes at block 2 while execution has already reached 5.
		// Importing 3 and 4 must advance the beacon head without rewinding execution.
		for _, b := range f.blks[2:4] {
			require.NoError(t, f.s.ReceiveBlock(f.ctx, b, b.Root()))
			persisted, err := f.s.cfg.BeaconDB.HeadBlockRoot()
			require.NoError(t, err)
			require.Equal(t, b.Root(), persisted)
			require.Equal(t, true, f.s.lastForkchoiceUpdate == nil)
			require.Equal(t, 0, len(engine.checkpoints), "replay requested an older canonical execution head")
		}
		// Reconcile at the execution tip, then continue normal forward sync.
		for i, b := range f.blks[4:] {
			require.NoError(t, f.s.ReceiveBlock(f.ctx, b, b.Root()))
			require.Equal(t, b.Root(), f.s.CachedHeadRoot())
			require.Equal(t, i+1, len(engine.checkpoints))
			p, err := b.Block().Body().Execution()
			require.NoError(t, err)
			require.Equal(t, bytesutil.ToBytes64(p.BlockHash()), engine.checkpoints[i].head)
		}
		require.Equal(t, 4, engine.payloads)
		close(f.s.syncComplete)
		f.s.reconcileDeferredForkchoice()
		require.Equal(t, 2, len(engine.checkpoints), "caught-up head already acknowledged")
	})
}

func TestReceiveBlock_RestartReplayRequiresCanonicalAncestor(t *testing.T) {
	for _, tc := range []struct {
		name  string
		setup func(*batchExecutionFixture, *replayEngine)
	}{
		{"regular sync", func(f *batchExecutionFixture, _ *replayEngine) { close(f.s.syncComplete) }},
		{"execution behind", func(_ *batchExecutionFixture, e *replayEngine) { e.tip = 2 }},
		{"missing tip", func(_ *batchExecutionFixture, e *replayEngine) { delete(e.canonical, e.tip) }},
		{"missing header", func(_ *batchExecutionFixture, e *replayEngine) { delete(e.canonical, 3) }},
		{"header RPC failure", func(_ *batchExecutionFixture, e *replayEngine) { e.lookupErr = context.DeadlineExceeded }},
		{"inconsistent tip", func(_ *batchExecutionFixture, e *replayEngine) { e.canonical[e.tip].Hash = e.canonical[3].Hash }},
		{"different hash", func(_ *batchExecutionFixture, e *replayEngine) { e.canonical[3].Hash[63] ^= 1 }},
		{"wrong height", func(_ *batchExecutionFixture, e *replayEngine) { e.canonical[3].Number.SetUint64(4) }},
		{"tip changed at same height", func(_ *batchExecutionFixture, e *replayEngine) {
			e.onLookup = func() {
				tip := e.canonical[e.tip].Copy()
				tip.Hash[63] ^= 1
				e.canonical[e.tip] = tip
			}
		}},
		{"payload building", func(f *batchExecutionFixture, _ *replayEngine) {
			f.s.cfg.ProposerSlotIndexCache.SetProposerAndPayloadIDs(f.s.CurrentSlot()+1, 0, [8]byte{}, [32]byte{})
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			testRestartReplay(t, func(t *testing.T, f *batchExecutionFixture, engine *replayEngine) {
				tc.setup(f, engine)
				b := f.blks[2]
				require.NoError(t, f.s.ReceiveBlock(f.ctx, b, b.Root()))
				require.Equal(t, 1, len(engine.checkpoints))
				p, err := b.Block().Body().Execution()
				require.NoError(t, err)
				require.Equal(t, bytesutil.ToBytes64(p.BlockHash()), engine.checkpoints[0].head)
			})
		})
	}
}

func TestReceiveBlock_RestartReplayHandoff(t *testing.T) {
	testRestartReplay(t, func(t *testing.T, f *batchExecutionFixture, engine *replayEngine) {
		f.engine.ErrNewPayload = execution.ErrAcceptedSyncingPayloadStatus
		store := &executionSafeHashStore{ForkChoicer: f.s.cfg.ForkChoiceStore}
		f.s.cfg.ForkChoiceStore = store
		b := f.blks[2]
		require.NoError(t, f.s.ReceiveBlock(f.ctx, b, b.Root()))
		optimistic, err := f.s.IsOptimistic(f.ctx)
		require.NoError(t, err)
		require.Equal(t, true, optimistic, "an omitted update must not validate the head")

		// The safe hash can change without a new head. Flush the latest checkpoints
		// at handoff and retry a lost response through the regular head update.
		store.Lock()
		store.safeHash = engine.canonical[2].Hash
		store.Unlock()
		f.s.UpdateHead(f.ctx, 4)
		require.Equal(t, 0, len(engine.checkpoints))
		close(f.s.syncComplete)
		f.engine.ErrForkchoiceUpdated = errors.New("response lost")
		f.s.reconcileDeferredForkchoice()
		require.Equal(t, 1, len(engine.checkpoints))
		require.Equal(t, true, f.s.lastForkchoiceUpdate == nil)
		require.Equal(t, store.safeHash, engine.checkpoints[0].safe)
		require.Equal(t, [64]byte(engine.canonical[3].Hash), engine.checkpoints[0].head)
		f.engine.ErrForkchoiceUpdated = nil
		f.s.UpdateHead(f.ctx, 4)
		f.s.UpdateHead(f.ctx, 4)
		require.Equal(t, 2, len(engine.checkpoints))
		require.Equal(t, engine.checkpoints[0], engine.checkpoints[1])
		optimistic, err = f.s.IsOptimistic(f.ctx)
		require.NoError(t, err)
		require.Equal(t, false, optimistic)
	})
}

func TestReceiveBlock_RestartReplayReorg(t *testing.T) {
	testRestartReplay(t, func(t *testing.T, f *batchExecutionFixture, engine *replayEngine) {
		b := f.blks[2]
		require.NoError(t, f.s.ReceiveBlock(f.ctx, b, b.Root()))
		require.Equal(t, 0, len(engine.checkpoints))
		alternate, _ := emptyBranchBlock(t, f, f.states[1], 4, 'd')
		driftGenesisTime(f.s, int64(params.BeaconConfig().SlotsPerEpoch)+1, 0)
		voteForRoot(t, f, alternate.Root(), 1)
		require.NoError(t, f.s.ReceiveBlock(f.ctx, alternate, alternate.Root()))
		require.Equal(t, alternate.Root(), f.s.CachedHeadRoot())
		require.Equal(t, 1, len(engine.checkpoints))
		require.Equal(t, [64]byte(engine.canonical[4].Hash), engine.checkpoints[0].head)
	})
}

type interruptedValidForkchoiceEngine struct {
	*mockExecution.EngineClient
	hash      [64]byte
	interrupt func()
	calls     int
}

func (e *interruptedValidForkchoiceEngine) ForkchoiceUpdated(ctx context.Context, fcs *enginev1.ForkchoiceState, attr payloadattribute.Attributer) (*enginev1.PayloadIDBytes, []byte, error) {
	pid, lvh, err := e.EngineClient.ForkchoiceUpdated(ctx, fcs, attr)
	if bytesutil.ToBytes64(fcs.HeadBlockHash) == e.hash {
		e.calls++
		if err == nil && e.interrupt != nil {
			interrupt := e.interrupt
			e.interrupt = nil
			interrupt()
		}
	}
	return pid, lvh, err
}

func TestReceiveBlockBatch_RetainsValidForkchoiceOnCancellation(t *testing.T) {
	for _, mode := range []string{"healthy", "cancelled", "deadline exceeded"} {
		t.Run(mode, func(t *testing.T) {
			f := newBatchExecutionFixture(t, 3)
			incoming := f.blks[2]
			alternate, _ := emptyBranchBlock(t, f, f.states[1], 4, 'd')
			payload, err := incoming.Block().Body().Execution()
			require.NoError(t, err)
			// NewPayload stays SYNCING; only FCU validates this branch.
			f.engine.ErrForkchoiceUpdated = nil
			engine := &interruptedValidForkchoiceEngine{EngineClient: f.engine, hash: bytesutil.ToBytes64(payload.BlockHash())}
			f.s.cfg.ExecutionEngineCaller = engine
			synctest.Test(t, func(t *testing.T) {
				t.Cleanup(synctest.Wait)
				driftGenesisTime(f.s, 4, 0)
				ctx, cancel := context.WithCancel(f.ctx)
				defer cancel()
				var wantErr error
				switch mode {
				case "cancelled":
					engine.interrupt = cancel
					wantErr = context.Canceled
				case "deadline exceeded":
					var cancelDeadline context.CancelFunc
					ctx, cancelDeadline = context.WithTimeout(ctx, time.Second)
					defer cancelDeadline()
					engine.interrupt = func() { <-ctx.Done() }
					wantErr = context.DeadlineExceeded
				}
				events := make(chan *feed.Event, 32)
				sub := f.s.cfg.StateNotifier.StateFeed().Subscribe(events)
				defer sub.Unsubscribe()
				err = f.s.ReceiveBlockBatch(ctx, []blocks.ROBlock{incoming})
				wantHead := incoming.Root()
				if wantErr == nil {
					require.NoError(t, err)
				} else {
					require.ErrorIs(t, err, wantErr)
					assert.Equal(t, false, errors.Is(err, verification.ErrInvalid))
					wantHead = f.blks[1].Root()
				}
				published, err := f.s.HeadRoot(f.ctx)
				require.NoError(t, err)
				require.Equal(t, wantHead, bytesutil.ToBytes64(published), "cancellation still stops head publication")
				synctest.Wait()
				require.Equal(t, 1, engine.calls)
				for _, b := range f.blks[1:] {
					optimistic, err := f.s.IsOptimisticForRoot(f.ctx, b.Root())
					require.NoError(t, err)
					assert.Equal(t, false, optimistic, "retain VALID for the block and its ancestors")
				}
				optimistic, err := f.s.IsOptimistic(f.ctx)
				require.NoError(t, err)
				assert.Equal(t, false, optimistic, "refresh cached head optimism even when head publication stops")
				requireBlockEventOptimism(t, events, []blocks.ROBlock{incoming}, incoming.Block().Slot())
				// A sibling becomes head before another FCU can repair C3.
				// Duplicate gossip and later head updates must preserve C3's VALID.
				driftGenesisTime(f.s, int64(params.BeaconConfig().SlotsPerEpoch)+1, 0)
				voteForRoot(t, f, alternate.Root(), 1)
				f.engine.ErrNewPayload = nil
				require.NoError(t, f.s.ReceiveBlock(f.ctx, alternate, alternate.Root()))
				synctest.Wait()
				require.Equal(t, alternate.Root(), f.s.CachedHeadRoot())
				for i := 0; i < 2; i++ {
					require.NoError(t, f.s.ReceiveBlock(f.ctx, incoming, incoming.Root()))
					f.s.UpdateHead(f.ctx, f.s.CurrentSlot())
					synctest.Wait()
				}
				optimistic, err = f.s.IsOptimisticForRoot(f.ctx, incoming.Root())
				require.NoError(t, err)
				assert.Equal(t, false, optimistic)
				require.Equal(t, 1, engine.calls, "head updates on another branch cannot repair this verdict")
			})
		})
	}
}

type failedForkchoiceValidationStore struct {
	forkchoice.ForkChoicer
	failure error
}

func (s *failedForkchoiceValidationStore) SetOptimisticToValid(ctx context.Context, root [64]byte) error {
	if s.failure != nil {
		err := s.failure
		s.failure = nil
		return err
	}
	return s.ForkChoicer.SetOptimisticToValid(ctx, root)
}

func TestNotifyForkchoiceUpdate_ValidationFailureRetries(t *testing.T) {
	f := newBatchExecutionFixture(t, 3)
	f.engine.ErrForkchoiceUpdated = nil
	engine := &checkpointRecordingEngine{EngineClient: f.engine}
	f.s.cfg.ExecutionEngineCaller = engine
	failure := errors.New("temporary forkchoice validation failure")
	f.s.cfg.ForkChoiceStore = &failedForkchoiceValidationStore{ForkChoicer: f.s.cfg.ForkChoiceStore, failure: failure}
	synctest.Test(t, func(t *testing.T) {
		t.Cleanup(synctest.Wait)
		driftGenesisTime(f.s, 4, 0)
		incoming := f.blks[2]
		err := f.s.ReceiveBlockBatch(f.ctx, []blocks.ROBlock{incoming})
		require.ErrorIs(t, err, failure)
		assert.Equal(t, false, errors.Is(err, verification.ErrInvalid))
		published, err := f.s.HeadRoot(f.ctx)
		require.NoError(t, err)
		require.Equal(t, f.blks[1].Root(), bytesutil.ToBytes64(published))
		require.Equal(t, true, f.s.lastForkchoiceUpdate == nil, "failed validation must not acknowledge the FCU")
		require.Equal(t, true, f.s.cfg.ForkChoiceStore.HasNode(incoming.Root()))
		require.Equal(t, 1, len(engine.checkpoints))
		// The accepted batch can retry the failed local update without replay.
		require.NoError(t, f.s.ReceiveBlockBatch(f.ctx, []blocks.ROBlock{incoming}))
		synctest.Wait()
		require.Equal(t, incoming.Root(), f.s.CachedHeadRoot())
		optimistic, err := f.s.IsOptimisticForRoot(f.ctx, incoming.Root())
		require.NoError(t, err)
		assert.Equal(t, false, optimistic)
		require.Equal(t, 2, len(engine.checkpoints))
		f.s.UpdateHead(f.ctx, 4)
		require.Equal(t, 2, len(engine.checkpoints), "deduplicate once validation succeeds")
	})
}

func TestService_UnchangedOptimisticHeadRetry(t *testing.T) {
	reset := features.InitWithReset(&features.Flags{})
	t.Cleanup(reset)
	f := newBatchExecutionFixture(t, 2)
	engine := &checkpointRecordingEngine{EngineClient: f.engine}
	f.s.cfg.ExecutionEngineCaller = engine
	optimistic, err := f.s.IsOptimistic(f.ctx)
	require.NoError(t, err)
	require.Equal(t, true, optimistic)
	synctest.Test(t, func(t *testing.T) {
		t.Cleanup(synctest.Wait)
		events := make(chan *feed.Event, 16)
		sub := f.s.cfg.StateNotifier.StateFeed().Subscribe(events)
		defer sub.Unsubscribe()
		// A status-only update must not prune operations or republish the head.
		require.NoError(t, f.s.cfg.AttPool.SaveUnaggregatedAttestation(f.blks[1].Block().Body().Attestations()[0]))
		for slot := primitives.Slot(3); slot <= 6; slot++ {
			if slot == 5 {
				// Execution finishes syncing without any new beacon blocks.
				f.engine.ErrForkchoiceUpdated = nil
			}
			driftGenesisTime(f.s, int64(slot), 0)
			require.NoError(t, f.s.NewSlot(f.ctx, slot))
			f.s.UpdateHead(f.ctx, slot)
			synctest.Wait()
			require.Equal(t, min(int(slot)-2, 3), len(engine.checkpoints), "retry SYNCING, then deduplicate VALID")
			optimistic, err := f.s.IsOptimistic(f.ctx)
			require.NoError(t, err)
			assert.Equal(t, slot < 5, optimistic)
			assert.Equal(t, f.blks[1].Root(), f.s.CachedHeadRoot())
			driftGenesisTime(f.s, int64(slot), -20)
			f.s.lateBlockTasks(f.ctx)
			synctest.Wait()
		}
		assert.Equal(t, 1, f.s.cfg.AttPool.UnaggregatedAttestationCount())
		for len(events) > 0 {
			typ := (<-events).Type
			assert.NotEqual(t, statefeed.NewHead, typ)
			assert.NotEqual(t, statefeed.Reorg, typ)
		}
	})
}

func TestService_TickExecutionFinality(t *testing.T) {
	setupEpochTransitionTest(t)
	for _, tc := range []struct {
		name      string
		nextBlock bool
		engineErr error
	}{
		{name: "unchanged head"},
		{name: "syncing response", engineErr: execution.ErrAcceptedSyncingPayloadStatus},
		{name: "retry failed notification", engineErr: errors.New("engine unavailable")},
		{name: "next head control", nextBlock: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newBatchExecutionFixture(t, 24)
			f.engine.ErrNewPayload, f.engine.ErrForkchoiceUpdated = nil, nil
			engine := &checkpointRecordingEngine{EngineClient: f.engine}
			f.s.cfg.ExecutionEngineCaller = engine
			synctest.Test(t, func(t *testing.T) {
				t.Cleanup(synctest.Wait)
				driftGenesisTime(f.s, 23, 0)
				require.NoError(t, f.s.ReceiveBlockBatch(f.ctx, f.blks[2:23]))
				synctest.Wait()
				require.Equal(t, 1, len(engine.checkpoints))
				before := engine.checkpoints[0]
				require.Equal(t, primitives.Epoch(0), f.s.cfg.ForkChoiceStore.FinalizedCheckpoint().Epoch)
				oldHead, err := f.s.HeadRoot(f.ctx)
				require.NoError(t, err)
				events := make(chan *feed.Event, 16)
				sub := f.s.cfg.StateNotifier.StateFeed().Subscribe(events)
				defer sub.Unsubscribe()
				f.engine.ErrForkchoiceUpdated = tc.engineErr
				driftGenesisTime(f.s, 24, 0)
				require.NoError(t, f.s.NewSlot(f.ctx, 24))
				f.s.UpdateHead(f.ctx, 24)
				synctest.Wait()
				require.Equal(t, 2, len(engine.checkpoints), "checkpoint change must notify execution immediately")
				calls := 2
				if tc.engineErr != nil {
					f.engine.ErrForkchoiceUpdated = nil
					f.s.UpdateHead(f.ctx, 24)
					synctest.Wait()
					calls++
					require.Equal(t, calls, len(engine.checkpoints), "pending validation must be retried")
				}
				require.Equal(t, primitives.Epoch(2), f.s.cfg.ForkChoiceStore.FinalizedCheckpoint().Epoch)
				currentHead, err := f.s.HeadRoot(f.ctx)
				require.NoError(t, err)
				require.DeepEqual(t, oldHead, currentHead)
				finalizedPayload, err := f.blks[11].Block().Body().Execution()
				require.NoError(t, err)
				want := bytesutil.ToBytes64(finalizedPayload.BlockHash())
				require.NotEqual(t, before.finalized, want)
				last := engine.checkpoints[len(engine.checkpoints)-1]
				assert.Equal(t, before.head, last.head)
				assert.Equal(t, want, last.finalized)
				for len(events) > 0 {
					typ := (<-events).Type
					assert.NotEqual(t, statefeed.NewHead, typ, "checkpoint-only update must not publish a head event")
					assert.NotEqual(t, statefeed.Reorg, typ)
				}
				// Repeated calls with validated checkpoints must be deduplicated.
				f.s.UpdateHead(f.ctx, 24)
				driftGenesisTime(f.s, 25, 0)
				require.NoError(t, f.s.NewSlot(f.ctx, 25))
				f.s.UpdateHead(f.ctx, 25)
				synctest.Wait()
				require.Equal(t, calls, len(engine.checkpoints))
				if tc.nextBlock {
					require.NoError(t, f.s.ReceiveBlock(f.ctx, f.blks[23], f.blks[23].Root()))
					synctest.Wait()
					require.Equal(t, calls+1, len(engine.checkpoints))
					assert.Equal(t, want, engine.checkpoints[calls].finalized)
				}
			})
		})
	}
}

type executionSafeHashStore struct {
	forkchoice.ForkChoicer
	safeHash [64]byte
}

func (s *executionSafeHashStore) UnrealizedJustifiedPayloadBlockHash() [64]byte {
	return s.safeHash
}

func TestService_ExecutionSafeHashUpdate(t *testing.T) {
	f := newBatchExecutionFixture(t, 2)
	f.engine.ErrForkchoiceUpdated = nil
	engine := &checkpointRecordingEngine{EngineClient: f.engine}
	f.s.cfg.ExecutionEngineCaller = engine
	payload, err := f.blks[0].Block().Body().Execution()
	require.NoError(t, err)
	store := &executionSafeHashStore{ForkChoicer: f.s.cfg.ForkChoiceStore, safeHash: bytesutil.ToBytes64(payload.BlockHash())}
	f.s.cfg.ForkChoiceStore = store
	synctest.Test(t, func(t *testing.T) {
		t.Cleanup(synctest.Wait)
		driftGenesisTime(f.s, 3, 0)
		// Retain an attestation included in the existing head to detect any
		// accidental pruning during a checkpoint-only notification.
		require.NoError(t, f.s.cfg.AttPool.SaveUnaggregatedAttestation(f.blks[1].Block().Body().Attestations()[0]))
		f.s.UpdateHead(f.ctx, 3)
		synctest.Wait()
		require.Equal(t, 1, len(engine.checkpoints))
		require.Equal(t, store.safeHash, engine.checkpoints[0].safe)
		require.Equal(t, [64]byte{}, engine.checkpoints[0].finalized)
		require.Equal(t, f.blks[1].Root(), f.s.CachedHeadRoot())
		require.Equal(t, 1, f.s.cfg.AttPool.UnaggregatedAttestationCount())
		f.s.UpdateHead(f.ctx, 3)
		synctest.Wait()
		require.Equal(t, 1, len(engine.checkpoints))

		// An RPC error leaves the engine's state uncertain. If a safe candidate
		// is discarded afterwards, resend the previously accepted checkpoint
		// too: the failed request may already have changed execution's view.
		acceptedSafe := store.safeHash
		store.safeHash = [64]byte{}
		f.engine.ErrForkchoiceUpdated = errors.New("engine response lost")
		f.s.UpdateHead(f.ctx, 3)
		synctest.Wait()
		require.Equal(t, 2, len(engine.checkpoints))
		store.safeHash = acceptedSafe
		f.engine.ErrForkchoiceUpdated = nil
		f.s.UpdateHead(f.ctx, 3)
		synctest.Wait()
		require.Equal(t, 3, len(engine.checkpoints))
		require.Equal(t, acceptedSafe, engine.checkpoints[2].safe)
		f.s.UpdateHead(f.ctx, 3)
		synctest.Wait()
		require.Equal(t, 3, len(engine.checkpoints))
	})
}

func TestService_ExecutionUpdateAfterProposal(t *testing.T) {
	for _, reorgDuringRPC := range []bool{false, true} {
		for _, rpcFailure := range []bool{false, true} {
			name := map[bool]string{false: "proposal before reorg", true: "proposal finishes after reorg"}[reorgDuringRPC]
			name += map[bool]string{false: "/VALID", true: "/response lost"}[rpcFailure]
			t.Run(name, func(t *testing.T) {
				f := newBatchExecutionFixture(t, 2)
				f.engine.ErrNewPayload, f.engine.ErrForkchoiceUpdated = nil, nil
				replacement, _ := emptyBranchBlock(t, f, f.states[1].Copy(), 3, 'r')
				oldPayload, err := f.blks[1].Block().Body().Execution()
				require.NoError(t, err)
				newPayload, err := replacement.Block().Body().Execution()
				require.NoError(t, err)
				require.NotEqual(t, bytesutil.ToBytes64(oldPayload.BlockHash()), bytesutil.ToBytes64(newPayload.BlockHash()))
				engine := &checkpointRecordingEngine{EngineClient: f.engine}
				f.s.cfg.ExecutionEngineCaller = engine
				synctest.Test(t, func(t *testing.T) {
					t.Cleanup(synctest.Wait)
					driftGenesisTime(f.s, 3, 0)
					f.s.cfg.ForkChoiceStore.Lock()
					err := f.s.cfg.ForkChoiceStore.UpdateJustifiedCheckpoint(f.ctx, &forktypes.Checkpoint{Root: f.s.originBlockRoot})
					f.s.cfg.ForkChoiceStore.Unlock()
					require.NoError(t, err)
					f.s.UpdateHead(f.ctx, 3)
					require.Equal(t, 1, len(engine.checkpoints))
					f.s.InvalidateForkchoiceUpdate()
					reorg := func() {
						require.NoError(t, f.s.ReceiveBlock(f.ctx, replacement, replacement.Root()))
						require.Equal(t, replacement.Root(), f.s.CachedHeadRoot())
					}
					if reorgDuringRPC {
						reorg()
					}
					if rpcFailure {
						f.engine.ErrForkchoiceUpdated = errors.New("proposal FCU response lost")
					}
					// The proposer uses the same engine independently of head
					// updates. Its stale parent can be accepted after the reorg.
					_, _, err = engine.ForkchoiceUpdated(f.ctx, &enginev1.ForkchoiceState{HeadBlockHash: oldPayload.BlockHash()}, nil)
					if rpcFailure {
						require.ErrorIs(t, err, f.engine.ErrForkchoiceUpdated)
					} else {
						require.NoError(t, err)
					}
					f.s.InvalidateForkchoiceUpdate()
					f.engine.ErrForkchoiceUpdated = nil
					if !reorgDuringRPC {
						reorg()
					}
					before := len(engine.checkpoints)
					f.s.UpdateHead(f.ctx, 3)
					wantCalls := before
					if reorgDuringRPC {
						wantCalls++
					}
					require.Equal(t, wantCalls, len(engine.checkpoints), "reconcile after a late proposal response")
					require.Equal(t, bytesutil.ToBytes64(newPayload.BlockHash()), engine.checkpoints[wantCalls-1].head)
					published, err := f.s.HeadRoot(f.ctx)
					require.NoError(t, err)
					require.Equal(t, replacement.Root(), bytesutil.ToBytes64(published))
					f.s.UpdateHead(f.ctx, 3)
					require.Equal(t, wantCalls, len(engine.checkpoints), "deduplicate again after successful reconciliation")
				})
			})
		}
	}
}
