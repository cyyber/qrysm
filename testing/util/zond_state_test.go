package util

import (
	"context"
	"fmt"
	"testing"

	"github.com/theQRL/qrysm/beacon-chain/core/helpers"
	fieldparams "github.com/theQRL/qrysm/config/fieldparams"
	"github.com/theQRL/qrysm/config/params"
	"github.com/theQRL/qrysm/testing/require"
)

func TestDeterministicGenesisState_100Validators(t *testing.T) {
	validatorCount := uint64(100)
	beaconState, privKeys := DeterministicGenesisStateZond(t, validatorCount)
	activeValidators, err := helpers.ActiveValidatorCount(context.Background(), beaconState, 0)
	require.NoError(t, err)

	// lint:ignore uintcast -- test code
	if len(privKeys) != int(validatorCount) {
		t.Fatalf("expected amount of private keys %d to match requested amount of validators %d", len(privKeys), validatorCount)
	}
	if activeValidators != validatorCount {
		t.Fatalf("expected validators in state %d to match requested amount %d", activeValidators, validatorCount)
	}
}

func TestDeterministicGenesisStateZond(t *testing.T) {
	st, k := DeterministicGenesisStateZond(t, params.BeaconConfig().MaxCommitteesPerSlot)
	require.Equal(t, params.BeaconConfig().MaxCommitteesPerSlot, uint64(len(k)))
	require.Equal(t, params.BeaconConfig().MaxCommitteesPerSlot, uint64(st.NumValidators()))
}

func TestDeterministicGenesisStateZondWithBlockHash(t *testing.T) {
	original, _ := DeterministicGenesisStateZond(t, 16)
	require.DeepEqual(t, original.ExecutionData().DepositRoot, original.ExecutionData().BlockHash)

	hash := [fieldparams.ExecutionBlockHashLength]byte{1, 2, 3}
	st, _ := DeterministicGenesisStateZondWithBlockHash(t, 16, fmt.Sprintf("0x%x", hash))
	require.DeepEqual(t, original.ExecutionData().DepositRoot, st.ExecutionData().DepositRoot)
	require.DeepEqual(t, original.GenesisValidatorsRoot(), st.GenesisValidatorsRoot())
	require.DeepEqual(t, hash[:], st.ExecutionData().BlockHash)
	mix, err := st.RandaoMixAtIndex(0)
	require.NoError(t, err)
	require.DeepEqual(t, hash[:], mix)
}

func TestGenesisBeaconStateZond(t *testing.T) {
	ctx := context.Background()
	deposits, _, err := DeterministicDepositsAndKeys(params.BeaconConfig().MaxCommitteesPerSlot)
	require.NoError(t, err)
	executionData, err := DeterministicExecutionData(len(deposits))
	require.NoError(t, err)
	gt := uint64(10000)
	st, err := GenesisBeaconStateZond(ctx, deposits, gt, executionData)
	require.NoError(t, err)
	require.Equal(t, gt, st.GenesisTime())
	require.Equal(t, params.BeaconConfig().MaxCommitteesPerSlot, uint64(st.NumValidators()))
}
