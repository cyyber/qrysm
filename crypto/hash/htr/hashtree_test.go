package htr

import (
	"encoding/hex"
	"sync"
	"testing"

	"github.com/theQRL/qrysm/testing/require"
)

// seq returns n bytes that count up from offset, modulo 251.
func seq(n, offset int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte((i + offset) % 251)
	}
	return b
}

func chunk(offset int) (c [ChunkSize]byte) {
	copy(c[:], seq(ChunkSize, offset))
	return c
}

func Test_VectorizedSHA3_512(t *testing.T) {
	largeSlice := make([][ChunkSize]byte, 32*minSliceSizeToParallelize)
	secondLargeSlice := make([][ChunkSize]byte, 32*minSliceSizeToParallelize)
	hash1 := make([][ChunkSize]byte, 16*minSliceSizeToParallelize)
	wg := sync.WaitGroup{}
	wg.Go(func() {
		tempHash := VectorizedSHA3_512(largeSlice)
		copy(hash1, tempHash)
	})
	wg.Wait()
	hash2 := VectorizedSHA3_512(secondLargeSlice)
	require.Equal(t, len(hash1), len(hash2))
	for i, r := range hash1 {
		require.Equal(t, r, hash2[i])
	}
	// Every pair of zero chunks hashes to the zero hash of depth one.
	require.Equal(t, ZeroHashes[1], hash2[0])
	require.Equal(t, ZeroHashes[1], hash2[len(hash2)-1])
}

// The expected values of the tests in this package come from an independent
// implementation of the SSZ specification with SHA3-512 and 64-byte chunks.
func Test_VectorizedSHA3_512_KnownAnswer(t *testing.T) {
	got := VectorizedSHA3_512([][ChunkSize]byte{chunk(0), chunk(1), chunk(2), chunk(3)})
	require.Equal(t, 2, len(got))
	require.Equal(t, "3db50334ed63a68d8d14cfc5295a79bd0dab00fae6c7751c04976984e42df0ef7146f3111c39ceabd0d9c04efa7d7150a89c6c40c407b91fb663a3d96b9817c4", hex.EncodeToString(got[0][:]))
	require.Equal(t, "bb92d3b0c443fd006727140856f9da693b1b30bc4e0609a8a0e0539d687933cb87b3d34b452b534a067ffb7e73b24c6eab3d073aae29152930df1ffad1cbd9df", hex.EncodeToString(got[1][:]))
}

// A long list is split between goroutines. The result must not depend on it.
func Test_VectorizedSHA3_512_ParallelMatchesSerial(t *testing.T) {
	input := make([][ChunkSize]byte, 2*minSliceSizeToParallelize+2)
	for i := range input {
		input[i] = chunk(i)
	}
	want := make([][ChunkSize]byte, len(input)/2)
	hashPairs(want, input)
	require.DeepEqual(t, want, VectorizedSHA3_512(input))
}

func Test_ZeroHashes(t *testing.T) {
	require.Equal(t, [ChunkSize]byte{}, ZeroHashes[0])
	require.Equal(t, "a16d68fbcbc9478268e6212438c63232c7f97bfa58e11e8427542b2b1e059bede9ad3a1fbcf91e20ae8d4b91c4e051a2eaba17622df73e4fa58489e432204363", hex.EncodeToString(ZeroHashes[1][:]))
	require.Equal(t, "dd07e84001f547f001e4e024b0b7e177a6d36055fe05ec430e212754aa318c82fb1c49b616ad120139f9efbaacb20cef7c43919535b4cf32a59e9b1cb1ccd3fd", hex.EncodeToString(ZeroHashes[2][:]))
	require.Equal(t, "1f58d9d4a2e760b4bfd61fb047bc8e9f80864618d6a1027ed2a5b25a80566681e10239b7f4b2566163f8d3f588183d5393a6f3646f0d275a4b7bcb181278b254", hex.EncodeToString(ZeroHashes[40][:]))
}

func Test_Depth(t *testing.T) {
	for v, want := range map[uint64]uint8{0: 0, 1: 0, 2: 1, 3: 2, 4: 2, 5: 3, 8: 3, 9: 4, 1 << 40: 40, 1<<40 + 1: 41, 1<<64 - 1: 64} {
		require.Equal(t, want, Depth(v), "depth of %d", v)
	}
}
