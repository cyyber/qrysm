package state_native_test

import (
	"context"
	"testing"

	"github.com/theQRL/go-qrl/common/hexutil"
	statenative "github.com/theQRL/qrysm/beacon-chain/state/state-native"
	"github.com/theQRL/qrysm/container/trie"
	"github.com/theQRL/qrysm/testing/require"
	"github.com/theQRL/qrysm/testing/util"
)

func TestBeaconStateMerkleProofs_zond(t *testing.T) {
	ctx := context.Background()
	zond, err := util.NewBeaconStateZond()
	require.NoError(t, err)
	htr, err := zond.HashTreeRoot(ctx)
	require.NoError(t, err)
	results := []string{
		"0xaa00c6f27174e5ff2608dd696fcce943283054834734f1e6c30bacd1691dbb4038d6655031576764286a552c37c73697eea508cab2ef06e324c2f038f85420a2",
		"0x720be84b8e12a639c68537624eed6ba34bf204c6a4e773af05e683ff3032bdb01a996bc632b880bf48b3066c6c866975cf0465d7648e4e50d06acdd7e9f80534",
		"0x59f8dff32296551a68891dbb6230552160ed975b9567af8e88ea97fa56cfa15001254f7e09f7a2ed89eee60704c266089cbfd76e846b224fea2bb92f6fb663b0",
		"0x7ac74d619afc01cd80e969f5934481c681fa7e99c339094f5f6fcea8f9bdf5f7d772046739ac7628e79df9f7913c9da2f4c2461f8e46edbc9001df5c05a36963",
		"0x6562c319b0d5f4422bac23335d176b26400fea2a7e66e07dab8a67bf25b0ff7ce8597f5e66d0a98ddfdf53c7b8e50214e5fdad2d98c9ffed8ed0a3e219998b8f",
	}
	t.Run("current sync committee", func(t *testing.T) {
		cscp, err := zond.CurrentSyncCommitteeProof(ctx)
		require.NoError(t, err)
		require.Equal(t, len(cscp), 5)
		for i, bytes := range cscp {
			require.Equal(t, results[i], hexutil.Encode(bytes))
		}
		committee, err := zond.CurrentSyncCommittee()
		require.NoError(t, err)
		position, err := zond.(*statenative.BeaconState).CurrentSyncCommitteeGeneralizedIndex()
		require.NoError(t, err)
		requireProofVerifies(t, htr[:], committee, position, cscp)
	})
	t.Run("next sync committee", func(t *testing.T) {
		nscp, err := zond.NextSyncCommitteeProof(ctx)
		require.NoError(t, err)
		require.Equal(t, len(nscp), 5)
		for i, bytes := range nscp {
			require.Equal(t, results[i], hexutil.Encode(bytes))
		}
		committee, err := zond.NextSyncCommittee()
		require.NoError(t, err)
		position, err := zond.(*statenative.BeaconState).NextSyncCommitteeGeneralizedIndex()
		require.NoError(t, err)
		requireProofVerifies(t, htr[:], committee, position, nscp)
	})
	t.Run("finalized root", func(t *testing.T) {
		finalizedRoot := zond.FinalizedCheckpoint().Root
		proof, err := zond.FinalizedRootProof(ctx)
		require.NoError(t, err)
		gIndex := statenative.FinalizedRootGeneralizedIndex()
		valid := trie.VerifyMerkleProof(htr[:], finalizedRoot, gIndex, proof)
		require.Equal(t, true, valid)
	})
	t.Run("emission fields change proofs on the selected branch", func(t *testing.T) {
		branch := zond.Copy()
		branch.SetEmissionPool(123, 456)
		branch.SetEpochRewardCap(789)
		proof, err := branch.FinalizedRootProof(ctx)
		require.NoError(t, err)
		root, err := branch.HashTreeRoot(ctx)
		require.NoError(t, err)
		leaf := branch.FinalizedCheckpoint().Root
		idx := statenative.FinalizedRootGeneralizedIndex()
		require.Equal(t, true, trie.VerifyMerkleProof(root[:], leaf, idx, proof))
		require.Equal(t, false, trie.VerifyMerkleProof(htr[:], leaf, idx, proof))
	})
	t.Run("recomputes root on dirty fields", func(t *testing.T) {
		currentRoot, err := zond.HashTreeRoot(ctx)
		require.NoError(t, err)
		cpt := zond.FinalizedCheckpoint()
		require.NoError(t, err)

		// Edit the checkpoint.
		cpt.Epoch = 100
		require.NoError(t, zond.SetFinalizedCheckpoint(cpt))

		// Produce a proof for the finalized root.
		proof, err := zond.FinalizedRootProof(ctx)
		require.NoError(t, err)

		// We expect the previous step to have triggered
		// a recomputation of dirty fields in the beacon state, resulting
		// in a new hash tree root as the finalized checkpoint had previously
		// changed and should have been marked as a dirty state field.
		// The proof validity should be false for the old root, but true for the new.
		finalizedRoot := zond.FinalizedCheckpoint().Root
		gIndex := statenative.FinalizedRootGeneralizedIndex()
		valid := trie.VerifyMerkleProof(currentRoot[:], finalizedRoot, gIndex, proof)
		require.Equal(t, false, valid)

		newRoot, err := zond.HashTreeRoot(ctx)
		require.NoError(t, err)

		valid = trie.VerifyMerkleProof(newRoot[:], finalizedRoot, gIndex, proof)
		require.Equal(t, true, valid)
	})
}

// requireProofVerifies checks a top-level state field proof against the state
// root, so the expected branch values above are anchored to the root rather
// than only to a previous run. The state tree has depth 5 (len(proof)), so the
// generalized index of the field at position p is 2^5 + p.
func requireProofVerifies(t *testing.T, stateRoot []byte, field interface {
	HashTreeRoot() ([64]byte, error)
}, position uint64, proof [][]byte) {
	leaf, err := field.HashTreeRoot()
	require.NoError(t, err)
	gIndex := uint64(1)<<uint64(len(proof)) + position
	require.Equal(t, true, trie.VerifyMerkleProof(stateRoot, leaf[:], gIndex, proof))
}
