package blockchain

import (
	"bytes"
	"context"
	"fmt"
	"math/big"
	"time"

	"github.com/pkg/errors"
	"github.com/sirupsen/logrus"
	executiontypes "github.com/theQRL/qrysm/beacon-chain/execution/types"
	doublylinkedtree "github.com/theQRL/qrysm/beacon-chain/forkchoice/doubly-linked-tree"
	"github.com/theQRL/qrysm/beacon-chain/state"
	"github.com/theQRL/qrysm/config/features"
	fieldparams "github.com/theQRL/qrysm/config/fieldparams"
	"github.com/theQRL/qrysm/config/params"
	"github.com/theQRL/qrysm/consensus-types/interfaces"
	"github.com/theQRL/qrysm/consensus-types/primitives"
	"github.com/theQRL/qrysm/time/slots"
	"go.opencensus.io/trace"
)

func (s *Service) isNewProposer(slot primitives.Slot) bool {
	_, _, ok := s.cfg.ProposerSlotIndexCache.GetProposerPayloadIDs(slot, [64]byte{} /* root */)
	return ok || features.Get().PrepareAllPayloads
}

func (s *Service) isNewHead(r [64]byte) bool {
	s.headLock.RLock()
	defer s.headLock.RUnlock()

	currentHeadRoot := s.originBlockRoot
	if s.head != nil {
		currentHeadRoot = s.headRoot()
	}

	return r != currentHeadRoot || r == [64]byte{}
}

func (s *Service) getStateAndBlock(ctx context.Context, r [64]byte) (state.BeaconState, interfaces.ReadOnlySignedBeaconBlock, error) {
	if !s.hasBlockInInitSyncOrDB(ctx, r) {
		return nil, nil, errors.New("block does not exist")
	}
	newHeadBlock, err := s.getBlock(ctx, r)
	if err != nil {
		return nil, nil, err
	}
	headState, err := s.cfg.StateGen.StateByRoot(ctx, r)
	if err != nil {
		return nil, nil, err
	}
	return headState, newHeadBlock, nil
}

type executionForkchoice struct {
	headRoot      [64]byte
	safeHash      [fieldparams.ExecutionBlockHashLength]byte
	finalizedHash [fieldparams.ExecutionBlockHashLength]byte
}

// InvalidateForkchoiceUpdate forgets the engine's last acknowledged forkchoice.
// External FCU callers must call this before and after their RPC, including on
// error: an in-flight request can change execution after a chain-service FCU has
// completed. The next head update must then reconcile the selected head again.
// The caller must not hold the forkchoice lock.
func (s *Service) InvalidateForkchoiceUpdate() {
	s.cfg.ForkChoiceStore.Lock()
	defer s.cfg.ForkChoiceStore.Unlock()
	s.lastForkchoiceUpdate = nil
}

// executionForkchoiceState snapshots the execution update under the caller's
// forkchoice lock. A beacon head root also identifies its execution payload.
func (s *Service) executionForkchoiceState(headRoot [64]byte) executionForkchoice {
	return executionForkchoice{
		headRoot:      headRoot,
		safeHash:      s.cfg.ForkChoiceStore.UnrealizedJustifiedPayloadBlockHash(),
		finalizedHash: s.cfg.ForkChoiceStore.FinalizedPayloadBlockHash(),
	}
}

// forkchoiceUpdateWithExecution notifies execution when the head or checkpoint
// hashes change, or their validation is still pending. It returns true if the
// beacon head is updated. The caller must hold the forkchoice write lock.
func (s *Service) forkchoiceUpdateWithExecution(ctx context.Context, newHeadRoot [64]byte, proposingSlot primitives.Slot) (bool, error) {
	_, span := trace.StartSpan(ctx, "beacon-chain.blockchain.forkchoiceUpdateWithExecution")
	defer span.End()
	// Note: Use the service context here to avoid the parent context being ended during a forkchoice update.
	ctx = trace.NewContext(s.ctx, span)

	isNewHead := s.isNewHead(newHeadRoot)
	update := s.executionForkchoiceState(newHeadRoot)
	if !isNewHead && s.lastForkchoiceUpdate != nil && *s.lastForkchoiceUpdate == update {
		return false, nil
	}
	isNewProposer := s.isNewProposer(proposingSlot)
	if isNewHead && isNewProposer && !features.Get().DisableReorgLateBlocks {
		if s.shouldOverrideFCU(newHeadRoot, proposingSlot) {
			return false, nil
		}
	}
	headState, headBlock, err := s.getStateAndBlock(ctx, newHeadRoot)
	if err != nil {
		log.WithError(err).Error("Could not get forkchoice update argument")
		return false, nil
	}

	if !isNewProposer && s.replayingExecutionAncestor(ctx, newHeadRoot, headBlock.Block()) {
		// Still publish the beacon head below. An omitted FCU is not a VALID
		// response, even if we previously acknowledged the same checkpoints.
		s.lastForkchoiceUpdate = nil
		s.deferredForkchoiceUpdate = true
	} else {
		_, err = s.notifyForkchoiceUpdate(ctx, &notifyForkchoiceUpdateArg{
			headState: headState,
			headRoot:  newHeadRoot,
			headBlock: headBlock.Block(),
		})
		if err != nil {
			return false, errors.Wrap(err, "could not notify forkchoice update")
		}
	}
	if !isNewHead {
		return false, nil
	}

	if err := s.saveHead(ctx, newHeadRoot, headBlock, headState); err != nil {
		return false, errors.Wrap(err, "could not save head")
	}

	// Only need to prune attestations from pool if the head has changed.
	if err := s.pruneAttsFromPool(headBlock); err != nil {
		log.WithError(err).Error("Could not prune attestations from pool")
	}
	return true, nil
}

type executionHeaderReader interface {
	HeaderByNumber(context.Context, *big.Int) (*executiontypes.HeaderInfo, error)
}

// During startup the beacon chain can replay from its justified checkpoint
// while execution is already at the tip. Defer only a linear extension that
// is a strict canonical ancestor of a stable execution head. The caller holds
// the forkchoice write lock.
func (s *Service) replayingExecutionAncestor(ctx context.Context, root [32]byte, block interfaces.ReadOnlyBeaconBlock) bool {
	if s.syncComplete == nil {
		return false
	}
	select {
	case <-s.syncComplete:
		return false
	default:
	}
	s.headLock.RLock()
	current := s.headRoot()
	s.headLock.RUnlock()
	// A repeated check for the same deferred head can carry new checkpoints.
	// Any other change of branch must go through normal fork choice.
	retry := root == current && s.deferredForkchoiceUpdate
	if block.ParentRoot() != current && !retry {
		return false
	}
	reader, ok := s.cfg.ExecutionEngineCaller.(executionHeaderReader)
	if !ok {
		return false
	}
	payload, err := block.Body().Execution()
	if err != nil || payload == nil || payload.IsNil() {
		return false
	}

	// Bound the extra reads under the lock. If any evidence is unavailable
	// or inconsistent, keep the normal engine update and its validation.
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	var zeroHash [fieldparams.ExecutionBlockHashLength]byte
	tip, err := reader.HeaderByNumber(ctx, nil)
	if err != nil || tip == nil || tip.Number == nil || !tip.Number.IsUint64() ||
		tip.Number.Uint64() <= payload.BlockNumber() || tip.Hash == zeroHash {
		return false
	}
	n := new(big.Int).SetUint64(payload.BlockNumber())
	header, err := reader.HeaderByNumber(ctx, n)
	if err != nil || header == nil || header.Number == nil || header.Number.Cmp(n) != 0 ||
		header.Hash == zeroHash || header.Hash == tip.Hash || !bytes.Equal(header.Hash[:], payload.BlockHash()) {
		return false
	}
	// A concurrent reorg can replace the tip without changing its height.
	latest, err := reader.HeaderByNumber(ctx, nil)
	return err == nil && ctx.Err() == nil && latest != nil && latest.Number != nil &&
		latest.Number.Cmp(tip.Number) == 0 && latest.Hash == tip.Hash
}

func (s *Service) reconcileDeferredForkchoice() {
	s.cfg.ForkChoiceStore.RLock()
	pending := s.deferredForkchoiceUpdate
	s.cfg.ForkChoiceStore.RUnlock()
	if pending {
		s.UpdateHead(s.ctx, s.CurrentSlot()+1)
	}
}

// shouldOverrideFCU checks whether the incoming block is still subject to being
// reorged or not by the next proposer.
func (s *Service) shouldOverrideFCU(newHeadRoot [64]byte, proposingSlot primitives.Slot) bool {
	headWeight, err := s.cfg.ForkChoiceStore.Weight(newHeadRoot)
	if err != nil {
		log.WithError(err).WithField("root", fmt.Sprintf("%#x", newHeadRoot)).Warn("Could not determine node weight")
	}
	currentSlot := s.CurrentSlot()
	if proposingSlot == currentSlot {
		proposerHead := s.cfg.ForkChoiceStore.GetProposerHead()
		if proposerHead != newHeadRoot {
			return true
		}
		log.WithFields(logrus.Fields{
			"root":   fmt.Sprintf("%#x", newHeadRoot),
			"weight": headWeight,
		}).Infof("Attempted late block reorg aborted due to attestations at %d seconds",
			params.BeaconConfig().SecondsPerSlot)
		lateBlockFailedAttemptSecondThreshold.Inc()
	} else {
		if s.cfg.ForkChoiceStore.ShouldOverrideFCU() {
			return true
		}
		secs, err := slots.SecondsSinceSlotStart(currentSlot,
			uint64(s.genesisTime.Unix()), uint64(time.Now().Unix()))
		if err != nil {
			log.WithError(err).Error("Could not compute seconds since slot start")
		}
		if secs >= doublylinkedtree.ProcessAttestationsThreshold {
			log.WithFields(logrus.Fields{
				"root":   fmt.Sprintf("%#x", newHeadRoot),
				"weight": headWeight,
			}).Infof("Attempted late block reorg aborted due to attestations at %d seconds",
				doublylinkedtree.ProcessAttestationsThreshold)
			lateBlockFailedAttemptFirstThreshold.Inc()
		}
	}
	return false
}
