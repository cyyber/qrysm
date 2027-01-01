package state_native_test

import (
	"context"
	"encoding/hex"
	"fmt"
	"testing"

	"github.com/theQRL/go-bitfield"
	statenative "github.com/theQRL/qrysm/beacon-chain/state/state-native"
	"github.com/theQRL/qrysm/config/features"
	fieldparams "github.com/theQRL/qrysm/config/fieldparams"
	"github.com/theQRL/qrysm/config/params"
	"github.com/theQRL/qrysm/consensus-types/blocks"
	"github.com/theQRL/qrysm/encoding/bytesutil"
	enginev1 "github.com/theQRL/qrysm/proto/engine/v1"
	qrysmpb "github.com/theQRL/qrysm/proto/qrysm/v1alpha1"
	"github.com/theQRL/qrysm/testing/assert"
	"github.com/theQRL/qrysm/testing/require"
	"github.com/theQRL/qrysm/testing/util"
)

func TestSlashingsVectorSSZRoundTrip(t *testing.T) {
	params.SetupTestConfigCleanup(t)
	cfg := params.MainnetConfig()
	if fieldparams.Preset == "minimal" {
		cfg = params.MinimalSpecConfig()
	}
	params.OverrideBeaconConfig(cfg)
	require.NoError(t, cfg.ValidateStateLayout())
	st, err := util.NewBeaconStateZond()
	require.NoError(t, err)
	ctx := context.Background()
	before, err := st.HashTreeRoot(ctx)
	require.NoError(t, err)
	slashings := make([]uint64, fieldparams.SlashingsLength)
	slashings[0] = 11
	slashings[len(slashings)/2] = 22
	slashings[len(slashings)-1] = cfg.MaxEffectiveBalance
	require.NoError(t, st.SetSlashings(slashings))

	checkRootsAndEncoding := func() [64]byte {
		t.Helper()
		pb, err := statenative.ProtobufBeaconStateZond(st.ToProto())
		require.NoError(t, err)
		nativeRoot, err := st.HashTreeRoot(ctx)
		require.NoError(t, err)
		generatedRoot, err := pb.HashTreeRoot()
		require.NoError(t, err)
		require.Equal(t, generatedRoot, nativeRoot)
		encoded, err := st.MarshalSSZ()
		require.NoError(t, err)
		generatedEncoding, err := pb.MarshalSSZ()
		require.NoError(t, err)
		require.DeepEqual(t, generatedEncoding, encoded)
		decoded := new(qrysmpb.BeaconStateZond)
		require.NoError(t, decoded.UnmarshalSSZ(encoded))
		require.DeepEqual(t, st.Slashings(), decoded.Slashings)
		decodedRoot, err := decoded.HashTreeRoot()
		require.NoError(t, err)
		require.Equal(t, nativeRoot, decodedRoot)
		return nativeRoot
	}
	after := checkRootsAndEncoding()
	if before == after {
		t.Fatal("updating the slashings vector did not change the cached state root")
	}
	require.NoError(t, st.UpdateSlashingsAtIndex(uint64(len(slashings)-1), cfg.MaxEffectiveBalance+1))
	if checkRootsAndEncoding() == after {
		t.Fatal("updating the last slashings entry did not change the cached state root")
	}

	// Includes the former mainnet length (1024), which the generated encoder
	// and hasher must reject with the new layout.
	for _, size := range []int{0, len(slashings) - 1, len(slashings) + 1, 2 * len(slashings)} {
		t.Run(fmt.Sprintf("reject_length_%d", size), func(t *testing.T) {
			pb, err := statenative.ProtobufBeaconStateZond(st.ToProto())
			require.NoError(t, err)
			pb.Slashings = make([]uint64, size)
			if _, err := pb.MarshalSSZ(); err == nil {
				t.Fatalf("serialized a slashings vector with incorrect length %d", size)
			}
			if _, err := pb.HashTreeRoot(); err == nil {
				t.Fatalf("hashed a slashings vector with incorrect length %d", size)
			}
		})
	}
}

func TestParticipationBitsSSZRoot(t *testing.T) {
	params.SetupTestConfigCleanup(t)
	cfg := params.MainnetConfig()
	if fieldparams.Preset == "minimal" {
		cfg = params.MinimalSpecConfig()
	}
	params.OverrideBeaconConfig(cfg)
	ctx := context.Background()

	for _, experimental := range []bool{false, true} {
		t.Run(fmt.Sprintf("experimental=%t", experimental), func(t *testing.T) {
			reset := features.InitWithReset(&features.Flags{EnableExperimentalState: experimental})
			t.Cleanup(reset)
			for _, field := range []string{"previous", "current"} {
				t.Run(field, func(t *testing.T) {
					// Byte lists must keep their packed chunks until merkleization
					// with the list limit, including when they exceed one chunk.
					for _, size := range []int{0, 1, 31, 32, 33, 63, 64, 65, 128, 129} {
						t.Run(fmt.Sprintf("length=%d", size), func(t *testing.T) {
							st, err := util.NewBeaconStateZond()
							require.NoError(t, err)
							// Populate the native cache before updating participation.
							_, err = st.HashTreeRoot(ctx)
							require.NoError(t, err)
							bits := make([]byte, size)
							for i := range bits {
								bits[i] = byte(i%7 + 1)
							}
							if field == "previous" {
								require.NoError(t, st.SetPreviousParticipationBits(bits))
							} else {
								require.NoError(t, st.SetCurrentParticipationBits(bits))
							}
							pb, err := statenative.ProtobufBeaconStateZond(st.ToProto())
							require.NoError(t, err)
							nativeRoot, err := st.HashTreeRoot(ctx)
							require.NoError(t, err)
							generatedRoot, err := pb.HashTreeRoot()
							require.NoError(t, err)
							require.Equal(t, nativeRoot, generatedRoot)
						})
					}
				})
			}
		})
	}
}

func TestComputeFieldRootsWithHasher_Zond(t *testing.T) {
	beaconState, err := util.NewBeaconStateZond(util.FillRootsNaturalOptZond)
	require.NoError(t, err)
	require.NoError(t, beaconState.SetGenesisTime(123))
	require.NoError(t, beaconState.SetGenesisValidatorsRoot(genesisValidatorsRoot()))
	require.NoError(t, beaconState.SetSlot(123))
	require.NoError(t, beaconState.SetFork(fork()))
	require.NoError(t, beaconState.SetLatestBlockHeader(latestBlockHeader()))
	historicalRoots, err := util.PrepareRoots(int(params.BeaconConfig().SlotsPerHistoricalRoot))
	require.NoError(t, err)
	require.NoError(t, beaconState.SetHistoricalRoots(historicalRoots))
	require.NoError(t, beaconState.SetExecutionData(executionData()))
	require.NoError(t, beaconState.SetExecutionDataVotes([]*qrysmpb.ExecutionData{executionData()}))
	require.NoError(t, beaconState.SetExecutionDepositIndex(123))
	require.NoError(t, beaconState.SetValidators([]*qrysmpb.Validator{validator()}))
	require.NoError(t, beaconState.SetBalances([]uint64{1, 2, 3}))
	randaoMixes, err := util.PrepareRoots(int(params.BeaconConfig().EpochsPerHistoricalVector))
	require.NoError(t, err)
	require.NoError(t, beaconState.SetRandaoMixes(randaoMixes))
	require.NoError(t, beaconState.SetSlashings([]uint64{1, 2, 3}))
	require.NoError(t, beaconState.SetPreviousParticipationBits([]byte{1, 2, 3}))
	require.NoError(t, beaconState.SetCurrentParticipationBits([]byte{1, 2, 3}))
	require.NoError(t, beaconState.SetJustificationBits(justificationBits()))
	require.NoError(t, beaconState.SetPreviousJustifiedCheckpoint(checkpoint("previous")))
	require.NoError(t, beaconState.SetCurrentJustifiedCheckpoint(checkpoint("current")))
	require.NoError(t, beaconState.SetFinalizedCheckpoint(checkpoint("finalized")))
	require.NoError(t, beaconState.SetInactivityScores([]uint64{1, 2, 3}))
	require.NoError(t, beaconState.SetCurrentSyncCommittee(syncCommittee("current")))
	require.NoError(t, beaconState.SetNextSyncCommittee(syncCommittee("next")))
	wrappedHeader, err := blocks.WrappedExecutionPayloadHeaderZond(executionPayloadHeaderZond(), 0)
	require.NoError(t, err)
	require.NoError(t, beaconState.SetLatestExecutionPayloadHeader(wrappedHeader))
	beaconState.SetEmissionPool(123, 456)
	beaconState.SetEpochRewardCap(789)
	require.NoError(t, beaconState.SetNextWithdrawalIndex(123))
	require.NoError(t, beaconState.SetNextWithdrawalValidatorIndex(123))
	require.NoError(t, beaconState.AppendHistoricalSummaries(&qrysmpb.HistoricalSummary{
		BlockSummaryRoot: bytesutil.PadTo([]byte("block summary root"), 64),
		StateSummaryRoot: bytesutil.PadTo([]byte("state summary root"), 64),
	}))

	nativeState, ok := beaconState.(*statenative.BeaconState)
	require.Equal(t, true, ok)
	protoState, ok := nativeState.ToProtoUnsafe().(*qrysmpb.BeaconStateZond)
	require.Equal(t, true, ok)
	initState, err := statenative.InitializeFromProtoZond(protoState)
	require.NoError(t, err)
	s, ok := initState.(*statenative.BeaconState)
	require.Equal(t, true, ok)

	root, err := statenative.ComputeFieldRootsWithHasher(context.Background(), s)
	require.NoError(t, err)
	// The expected roots were computed independently of this code, from the
	// SSZ specification with SHA3-512 and 64-byte chunks.
	expectedHex := []string{
		"7b000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000", // genesis_time
		"67767200000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000", // genesis_validators_root
		"7b000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000", // slot
		"87f57719d0f5fa6eb06557facf60cd63b6d9ea85109bdddb313e5ed6834aca518125fd0fb0ff1890eef85b238f172315332f7a5a9d443af7aeaba03aa8042a81", // fork
		"e4867c8a88200b730f104162caf2959bd8e709c8490ae0497c36337593b302594946064f6e127ad9106ecb44d26a62a9ea45dfea4e43f182103cb6776ac6b926", // latest_block_header
		"237244340ef6e83fbb96d9bac38c9f7a68a6f5e0fc55baa6d992c794b321ca4e79d68a89ec4ca110dc58dffc0c78d93d0109fb062e4e56d62a8531dcf80ee373", // block_roots
		"237244340ef6e83fbb96d9bac38c9f7a68a6f5e0fc55baa6d992c794b321ca4e79d68a89ec4ca110dc58dffc0c78d93d0109fb062e4e56d62a8531dcf80ee373", // state_roots
		"c7b9963557fb51b8fe2c749bb8a377bfab1cd325e4bbd62cad296356f8b875b6d8eae114f7c3602e32e97416bcfcb3c64fe6859d1beb851ed61e2d089ca3473f", // historical_roots
		"1d84ba767d2e302bdcdfa04b7eb36d60f4aab8ef3bf659ecefda1f9c4fc7a6180b27035655be06f460697b107dad0930bacf7af8d1cfc809cb2f6336ea11313b", // execution_data
		"e540a2a9fd5d704fbd46ca4c7b729e0379fac80acbd1867f55da49bed409067c67e2c69c4c55a6df08824e6f30daf708ec798c2f2e196e405b940b07b2622ae8", // execution_data_votes
		"7b000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000", // execution_deposit_index
		"6e957e7de94cc3d62c7728cd77493d0c1485c6b12da336a35e242d1d964cc1ac0efd3e20bcff12c0004b9d04d9ed76ded56a052f790384dae762c0077c7d328a", // validators
		"ed00aed7251904e098f8116d38fd5c209f3ec53ff22a93d85fe9279a3cc9bc42142b2962134a649d15e0cff24a146a89f0238ae8c9b1270df63c28d38ebd747c", // balances
		"4a14e24f03bf15d43bc3923df8cb8ce6d7f5433e67bfb72cf5ff768c8b652f8539f3d713bc252b1e726869416ea9144495f70ae0b1c8c823f68c7877848e8ded", // randao_mixes
		"01000000000000000200000000000000030000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000", // slashings: the one chunk of the 3 entries set above
		"91b615802a2a7e07205164a303ff431b7c69480645bc0d294c1bc9dd8ddbd18bd9be89cbabb5dd97a27e05a23d1da0511be6bc0e2b90a7b92b8fce29064c5c9d", // previous_epoch_participation
		"91b615802a2a7e07205164a303ff431b7c69480645bc0d294c1bc9dd8ddbd18bd9be89cbabb5dd97a27e05a23d1da0511be6bc0e2b90a7b92b8fce29064c5c9d", // current_epoch_participation
		"02000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000", // justification_bits
		"724289ecf3f32e7294b671a783eb61900048bc1b64d237fde726eeccb90eb8133b092f07df51615e38728dd5ada7a4b6c771d109f3080f25e44bc97f9de71838", // previous_justified_checkpoint
		"58871d4211268338d3e9ee678e58cd89b040898586863d287ea86832ceba7f32d783ce171221588e715f034df911f5512caab252f73d744aebbd9f20b09f8c49", // current_justified_checkpoint
		"1efaec7db1726da70dae99a4bb03d59bbbe6f129d6497f59068b8222e430ab09b9b14f01dfec7c5f9224c30d1c0cf36ec9b2c0f6056c0c1259d7bbb71691df46", // finalized_checkpoint
		"ed00aed7251904e098f8116d38fd5c209f3ec53ff22a93d85fe9279a3cc9bc42142b2962134a649d15e0cff24a146a89f0238ae8c9b1270df63c28d38ebd747c", // inactivity_scores
		"acff8832d519c2c75188aa3bd74f2c089d44a5d9c1b6b5a184f8fe368b0a954378455be034fcccb73c0d3b21e3fb3174d32b8e7f2ac71b12c08e182a7c437b4d", // current_sync_committee
		"66c5c591cd67fd0e89f39e302a2d6e5749bcbfca411cbe59b09d18d89ad258801d50086b449aef689a424698f0e810a53c840019f829a73eb1b523bfd2b29d6a", // next_sync_committee
		"f2b1983e4e310995ef9bafadc7ed980f73a9b81d8bdaa699a1608afcf56769d39c9a7da0bd9978ecadba6a00e8d3f2ce720d54bf07be7cd6cae921953d487a6d", // latest_execution_payload_header
		"7b000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000", // next_withdrawal_index
		"7b000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000", // next_withdrawal_validator_index
		"819a9bf3aac974d58a14430fcb59479f79b02b654a4c35a512c7fda9a8d5b230ccc9f277567c7a1452fc52c6b5983dc64f084daa0eae276f415e2ccfc9b262dd", // historical_summaries
		"7b000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000", // emission_remaining
		"c8010000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000", // emission_remainder
		"15030000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000", // epoch_reward_cap
	}
	expected := make([][]byte, len(expectedHex))
	for i, h := range expectedHex {
		b, err := hex.DecodeString(h)
		require.NoError(t, err)
		expected[i] = b
	}
	assert.DeepEqual(t, expected, root)
}

func genesisValidatorsRoot() []byte {
	gvr := bytesutil.ToBytes64([]byte("gvr"))
	return gvr[:]
}

func fork() *qrysmpb.Fork {
	prev := bytesutil.ToBytes4([]byte("prev"))
	curr := bytesutil.ToBytes4([]byte("curr"))
	return &qrysmpb.Fork{
		PreviousVersion: prev[:],
		CurrentVersion:  curr[:],
		Epoch:           123,
	}
}

func latestBlockHeader() *qrysmpb.BeaconBlockHeader {
	pr := bytesutil.ToBytes64([]byte("parent"))
	sr := bytesutil.ToBytes64([]byte("state"))
	br := bytesutil.ToBytes64([]byte("body"))
	return &qrysmpb.BeaconBlockHeader{
		Slot:          123,
		ProposerIndex: 123,
		ParentRoot:    pr[:],
		StateRoot:     sr[:],
		BodyRoot:      br[:],
	}
}

func executionData() *qrysmpb.ExecutionData {
	dr := bytesutil.ToBytes64([]byte("deposit"))
	bh := bytesutil.ToBytes64([]byte("block"))
	return &qrysmpb.ExecutionData{
		DepositRoot:  dr[:],
		DepositCount: 123,
		BlockHash:    bh[:],
	}
}

func validator() *qrysmpb.Validator {
	pk := bytesutil.ToBytes48([]byte("public"))
	wc := bytesutil.ToBytes64([]byte("withdrawal"))
	return &qrysmpb.Validator{
		PublicKey:                  pk[:],
		WithdrawalRecipient:        wc[:],
		EffectiveBalance:           123,
		Slashed:                    true,
		ActivationEligibilityEpoch: 123,
		ActivationEpoch:            123,
		ExitEpoch:                  123,
		WithdrawableEpoch:          123,
	}
}

func pendingAttestation(prefix string) *qrysmpb.PendingAttestation {
	bbr := bytesutil.ToBytes64([]byte(prefix + "beacon"))
	r := bytesutil.ToBytes64([]byte(prefix + "root"))
	return &qrysmpb.PendingAttestation{
		AggregationBits: bitfield.Bitlist{0x00, 0xFF, 0xFF, 0xFF},
		Data: &qrysmpb.AttestationData{
			Slot:            123,
			CommitteeIndex:  123,
			BeaconBlockRoot: bbr[:],
			Source: &qrysmpb.Checkpoint{
				Epoch: 123,
				Root:  r[:],
			},
			Target: &qrysmpb.Checkpoint{
				Epoch: 123,
				Root:  r[:],
			},
		},
		InclusionDelay: 123,
		ProposerIndex:  123,
	}
}

func justificationBits() bitfield.Bitvector4 {
	v := bitfield.NewBitvector4()
	v.SetBitAt(1, true)
	return v
}

func checkpoint(prefix string) *qrysmpb.Checkpoint {
	r := bytesutil.ToBytes64([]byte(prefix + "root"))
	return &qrysmpb.Checkpoint{
		Epoch: 123,
		Root:  r[:],
	}
}

func syncCommittee(prefix string) *qrysmpb.SyncCommittee {
	pubkeys := make([][]byte, params.BeaconConfig().SyncCommitteeSize)
	for i := range pubkeys {
		key := bytesutil.ToBytes48([]byte(prefix + "pubkey"))
		pubkeys[i] = key[:]
	}
	return &qrysmpb.SyncCommittee{
		Pubkeys: pubkeys,
	}
}

func executionPayloadHeaderZond() *enginev1.ExecutionPayloadHeaderZond {
	ph := bytesutil.ToBytes64([]byte("parent"))
	fr := bytesutil.PadTo([]byte("fee"), fieldparams.FeeRecipientLength)
	sr := bytesutil.PadTo([]byte("state"), fieldparams.ExecutionRootLength)
	rr := bytesutil.PadTo([]byte("receipts"), fieldparams.ExecutionRootLength)
	lb := bytesutil.PadTo([]byte("logs"), 256)
	pr := bytesutil.ToBytes64([]byte("prev"))
	ed := bytesutil.ToBytes32([]byte("extra"))
	bf := bytesutil.ToBytes32([]byte("base"))
	bh := bytesutil.ToBytes64([]byte("block"))
	tr := bytesutil.ToBytes64([]byte("transactions"))
	wr := bytesutil.ToBytes64([]byte("withdrawals"))
	return &enginev1.ExecutionPayloadHeaderZond{
		ParentHash:       ph[:],
		FeeRecipient:     fr,
		StateRoot:        sr,
		ReceiptsRoot:     rr,
		LogsBloom:        lb,
		PrevRandao:       pr[:],
		BlockNumber:      0,
		GasLimit:         0,
		GasUsed:          0,
		Timestamp:        0,
		ExtraData:        ed[:],
		BaseFeePerGas:    bf[:],
		BlockHash:        bh[:],
		TransactionsRoot: tr[:],
		WithdrawalsRoot:  wr[:],
	}
}
