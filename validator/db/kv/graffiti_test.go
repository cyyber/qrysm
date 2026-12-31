package kv

import (
	"context"
	"testing"

	field_params "github.com/theQRL/qrysm/config/fieldparams"
	"github.com/theQRL/qrysm/crypto/hash"
	"github.com/theQRL/qrysm/testing/require"
	bolt "go.etcd.io/bbolt"
)

func TestStore_GraffitiOrderedIndex_ReadAndWrite(t *testing.T) {
	ctx := context.Background()
	db := setupDB(t, [][field_params.MLDSA87PubkeyLength]byte{})
	tests := []struct {
		name     string
		want     uint64
		write    uint64
		fileHash [64]byte
	}{
		{
			name:     "empty then write",
			want:     0,
			write:    15,
			fileHash: hash.Hash512([]byte("one")),
		},
		{
			name:     "update with same file hash",
			want:     15,
			write:    20,
			fileHash: hash.Hash512([]byte("one")),
		},
		{
			name:     "continued updates",
			want:     20,
			write:    21,
			fileHash: hash.Hash512([]byte("one")),
		},
		{
			name:     "reset with new file hash",
			want:     0,
			write:    10,
			fileHash: hash.Hash512([]byte("two")),
		},
		{
			name:     "read with new file hash",
			want:     10,
			fileHash: hash.Hash512([]byte("two")),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := db.GraffitiOrderedIndex(ctx, tt.fileHash)
			require.NoError(t, err)
			require.DeepEqual(t, tt.want, got)
			err = db.SaveGraffitiOrderedIndex(ctx, tt.write)
			require.NoError(t, err)
		})
	}
}

func TestStore_GraffitiOrderedIndex_UpgradeChecksum(t *testing.T) {
	ctx := t.Context()
	db := setupDB(t, nil)
	checksum := hash.Hash512([]byte("one"))
	require.NoError(t, db.SaveGraffitiOrderedIndex(ctx, 15))
	// Even a legacy checksum matching the first half of the new one must reset.
	require.NoError(t, db.db.Update(func(tx *bolt.Tx) error {
		return tx.Bucket(graffitiBucket).Put(graffitiFileHashKey, checksum[:32])
	}))
	index, err := db.GraffitiOrderedIndex(ctx, checksum)
	require.NoError(t, err)
	require.Equal(t, uint64(0), index)

	require.NoError(t, db.SaveGraffitiOrderedIndex(ctx, 1))
	index, err = db.GraffitiOrderedIndex(ctx, checksum)
	require.NoError(t, err)
	require.Equal(t, uint64(1), index)

	// Changes in the second half of the new checksum must also reset the index.
	checksum[63] ^= 1
	index, err = db.GraffitiOrderedIndex(ctx, checksum)
	require.NoError(t, err)
	require.Equal(t, uint64(0), index)
}
