package ssz_test

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/theQRL/go-bitfield"
	"github.com/theQRL/qrysm/encoding/ssz"
	"github.com/theQRL/qrysm/testing/assert"
	"github.com/theQRL/qrysm/testing/require"
)

const merkleizingListLimitError = "merkleizing list that is too large, over limit"

func TestBitlistRoot(t *testing.T) {
	capacity := uint64(10)
	bfield := bitfield.NewBitlist(capacity)
	expected := [64]byte{179, 222, 127, 224, 246, 159, 66, 129, 179, 139, 36, 175, 103, 253, 169, 34, 33, 104, 129, 146, 78, 148, 194, 82, 42, 129, 247, 25, 164, 166, 104, 137, 79, 167, 209, 247, 56, 6, 237, 9, 145, 139, 234, 32, 134, 155, 199, 0, 185, 148, 108, 245, 220, 150, 49, 231, 89, 92, 28, 196, 24, 158, 54, 100}

	result, err := ssz.BitlistRoot(bfield, capacity)
	require.NoError(t, err)
	assert.Equal(t, expected, result)
}

func TestBitlistRoot_ExactCapacity(t *testing.T) {
	for _, capacity := range []uint64{0, 1, 32, 255, 256, 257, 511, 512, 513} {
		t.Run(fmt.Sprint(capacity), func(t *testing.T) {
			_, err := ssz.BitlistRoot(bitfield.NewBitlist(capacity), capacity)
			require.NoError(t, err)
			_, err = ssz.BitlistRoot(bitfield.NewBitlist(capacity+1), capacity)
			assert.ErrorContains(t, "bitlist exceeds maximum capacity", err)
		})
	}
}

func TestBitwiseMerkleizeOverLimit(t *testing.T) {
	chunks := [][64]byte{
		{1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
		{11, 12, 13, 14, 15, 16, 17, 18, 19, 20},
	}
	count := uint64(2)
	limit := uint64(1)

	_, err := ssz.BitwiseMerkleize(chunks, count, limit)
	assert.ErrorContains(t, merkleizingListLimitError, err)
}

func TestBitwiseMerkleizeArrays(t *testing.T) {
	chunks := [][64]byte{
		{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32},
		{33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 62, 62, 63, 64},
	}
	count := uint64(2)
	limit := uint64(2)
	expected := [64]byte{222, 236, 128, 201, 130, 151, 237, 134, 34, 220, 120, 27, 76, 4, 73, 129, 240, 60, 137, 201, 193, 155, 251, 111, 244, 1, 136, 55, 39, 4, 249, 247, 76, 81, 46, 251, 130, 9, 52, 25, 200, 33, 217, 59, 6, 81, 75, 69, 223, 130, 42, 74, 179, 247, 144, 5, 173, 162, 41, 211, 126, 91, 198, 145}

	result, err := ssz.BitwiseMerkleize(chunks, count, limit)
	require.NoError(t, err)
	assert.Equal(t, expected, result)

	chunks = [][64]byte{
		{1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
		{11, 12, 13, 14, 15, 16, 17, 18, 19, 20},
	}
	count = uint64(2)
	limit = uint64(2)
	expected = [64]byte{119, 79, 211, 160, 113, 130, 171, 158, 181, 76, 67, 17, 131, 101, 173, 112, 58, 217, 99, 29, 1, 110, 178, 248, 209, 31, 19, 49, 3, 227, 209, 173, 113, 244, 202, 250, 214, 212, 99, 137, 138, 109, 231, 149, 111, 155, 206, 233, 177, 173, 95, 194, 215, 30, 96, 66, 81, 22, 55, 23, 32, 162, 10, 243}

	result, err = ssz.BitwiseMerkleize(chunks, count, limit)
	require.NoError(t, err)
	assert.Equal(t, expected, result)
}

func TestBitwiseMerkleizeArraysOverLimit(t *testing.T) {
	chunks := [][64]byte{
		{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32},
		{33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 62, 62, 63, 64},
	}
	count := uint64(2)
	limit := uint64(1)

	_, err := ssz.BitwiseMerkleize(chunks, count, limit)
	assert.ErrorContains(t, merkleizingListLimitError, err)
}

func TestPackByChunk(t *testing.T) {
	byteSlice2D := [][]byte{
		{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60},
		{1, 1, 2, 3, 5, 8, 13, 21, 34},
	}
	expected := [][64]byte{{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 1, 1, 2, 3},
		{5, 8, 13, 21, 34, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}}

	result, err := ssz.PackByChunk(byteSlice2D)
	require.NoError(t, err)
	assert.Equal(t, len(expected), len(result))
	for i, v := range expected {
		assert.DeepEqual(t, v, result[i])
	}
}

func TestPackByChunk_MixedSizes(t *testing.T) {
	for _, sizes := range [][]int{{64, 65}, {64, 1, 63}, {64, 0, 64}, {64, 64}} {
		t.Run(fmt.Sprint(sizes), func(t *testing.T) {
			items := make([][]byte, len(sizes))
			var flat []byte
			for i, size := range sizes {
				items[i] = bytes.Repeat([]byte{byte(i + 1)}, size)
				flat = append(flat, items[i]...)
			}
			chunks, err := ssz.PackByChunk(items)
			require.NoError(t, err)
			require.Equal(t, (len(flat)+63)/64, len(chunks))
			var packed []byte
			for _, chunk := range chunks {
				packed = append(packed, chunk[:]...)
			}
			assert.DeepEqual(t, flat, packed[:len(flat)])
			assert.DeepEqual(t, make([]byte, len(packed)-len(flat)), packed[len(flat):])
		})
	}
}

func TestMixInLength(t *testing.T) {
	byteSlice := [64]byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32}
	length := []byte{1, 2, 3}
	expected := [64]byte{26, 5, 185, 84, 246, 60, 50, 54, 26, 152, 209, 113, 48, 222, 52, 124, 136, 28, 228, 140, 175, 193, 94, 183, 19, 100, 159, 87, 178, 81, 95, 81, 164, 168, 82, 151, 95, 96, 171, 24, 192, 126, 152, 129, 41, 89, 141, 128, 212, 251, 181, 178, 90, 185, 169, 129, 49, 30, 252, 24, 101, 167, 255, 130}
	result := ssz.MixInLength(byteSlice, length)
	assert.Equal(t, expected, result)
}

func TestBitlistRoot_RejectsMalformed(t *testing.T) {
	cases := map[string]bitfield.Bitlist{
		"typed nil":           nil,
		"empty":               {},
		"zero final byte":     {0xff, 0x00},
		"oversized zero tail": {0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x00},
	}
	for name, bl := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := ssz.BitlistRoot(bl, 32)
			assert.ErrorContains(t, "bitlist has no length bit", err)
		})
	}
	_, err := ssz.BitlistRoot(nil, 32)
	assert.ErrorContains(t, "bitlist is nil", err)
	_, err = ssz.BitlistRoot(bitfield.NewBitlist(0), 32)
	require.NoError(t, err)

	// Pointers satisfy the interface too and must get the same validation.
	_, err = ssz.BitlistRoot((*bitfield.Bitlist)(nil), 32)
	assert.ErrorContains(t, "bitlist is nil", err)
	_, err = ssz.BitlistRoot(&bitfield.Bitlist{0xff, 0x00}, 32)
	assert.ErrorContains(t, "bitlist has no length bit", err)
	_, err = ssz.BitlistRoot(&bitfield.Bitlist{}, 32)
	assert.ErrorContains(t, "bitlist has no length bit", err)
	valid := bitfield.NewBitlist(5)
	valid.SetBitAt(2, true)
	wantRoot, err := ssz.BitlistRoot(valid, 32)
	require.NoError(t, err)
	gotRoot, err := ssz.BitlistRoot(&valid, 32)
	require.NoError(t, err)
	assert.Equal(t, wantRoot, gotRoot)
}

func TestBitwiseMerkleize_RejectsCountMismatch(t *testing.T) {
	chunks := make([][64]byte, 5)
	for i := range chunks {
		chunks[i][0] = byte(i + 1)
	}
	_, err := ssz.BitwiseMerkleize(chunks, 3, 8)
	assert.ErrorContains(t, "does not match", err)
	_, err = ssz.BitwiseMerkleize(chunks, 4, 4)
	assert.ErrorContains(t, "does not match", err)
	_, err = ssz.BitwiseMerkleize(chunks, 5, 8)
	require.NoError(t, err)
}
