package ssz_test

import (
	"crypto/sha3"
	"fmt"
	"testing"

	"github.com/theQRL/qrysm/crypto/hash"
	"github.com/theQRL/qrysm/encoding/ssz"
	"github.com/theQRL/qrysm/testing/assert"
)

func TestGetDepth(t *testing.T) {
	trieSize := uint64(896745231)
	expected := uint8(30)

	result := ssz.Depth(trieSize)
	assert.Equal(t, expected, result)
}

func TestMerkleizeCountGreaterThanLimit(t *testing.T) {
	hashFn := ssz.NewHasherFunc(hash.CustomSHA3_512Hasher())
	count := uint64(2)
	limit := uint64(1)
	chunks := [][]byte{{}}
	leafIndexer := func(i uint64) []byte {
		return chunks[i]
	}
	// Error if no panic
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("The code did not panic.")
		}
	}()
	ssz.Merkleize(hashFn, count, limit, leafIndexer)
}

func TestMerkleizeLimitAndCountAreZero(t *testing.T) {
	hashFn := ssz.NewHasherFunc(hash.CustomSHA3_512Hasher())
	count := uint64(0)
	limit := uint64(0)
	chunks := [][]byte{{}}
	leafIndexer := func(i uint64) []byte {
		return chunks[i]
	}
	var expected [64]byte
	result := ssz.Merkleize(hashFn, count, limit, leafIndexer)
	assert.Equal(t, expected, result)
}

func TestMerkleizeNormalPath(t *testing.T) {
	hashFn := ssz.NewHasherFunc(hash.CustomSHA3_512Hasher())
	count := uint64(2)
	limit := uint64(3)
	chunks := [][]byte{{1, 2, 3, 4}, {5, 6, 7, 8}, {9, 10, 11, 12}}
	leafIndexer := func(i uint64) []byte {
		return chunks[i]
	}
	expected := [64]byte{154, 203, 62, 215, 60, 126, 179, 145, 105, 203, 254, 154, 185, 231, 101, 25, 93, 168, 32, 66, 228, 85, 122, 107, 144, 255, 233, 142, 32, 172, 216, 3, 238, 76, 2, 155, 11, 170, 149, 174, 248, 196, 180, 97, 212, 206, 255, 56, 106, 68, 12, 85, 14, 129, 29, 138, 16, 195, 122, 73, 14, 120, 159, 153}
	result := ssz.Merkleize(hashFn, count, limit, leafIndexer)
	assert.Equal(t, expected, result)
}

func TestConstructProofCountGreaterThanLimit(t *testing.T) {
	hashFn := ssz.NewHasherFunc(hash.CustomSHA3_512Hasher())
	count := uint64(2)
	limit := uint64(1)
	chunks := [][]byte{{}}
	leafIndexer := func(i uint64) []byte {
		return chunks[i]
	}
	index := uint64(0)
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("The code did not panic.")
		}
	}()
	ssz.ConstructProof(hashFn, count, limit, leafIndexer, index)
}

func TestConstructProofIndexGreaterThanEqualToLimit(t *testing.T) {
	hashFn := ssz.NewHasherFunc(hash.CustomSHA3_512Hasher())
	count := uint64(1)
	limit := uint64(1)
	chunks := [][]byte{{}}
	leafIndexer := func(i uint64) []byte {
		return chunks[i]
	}
	index := uint64(1)
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("The code did not panic.")
		}
	}()
	ssz.ConstructProof(hashFn, count, limit, leafIndexer, index)
}

func TestConstructProofNormalPath(t *testing.T) {
	hashFn := ssz.NewHasherFunc(hash.CustomSHA3_512Hasher())
	count := uint64(2)
	limit := uint64(3)
	chunks := [][]byte{{1, 2, 3, 4}, {5, 6, 7, 8}, {9, 10, 11, 12}}
	leafIndexer := func(i uint64) []byte {
		return chunks[i]
	}
	index := uint64(1)
	expected := [][64]byte{
		{1, 2, 3, 4, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		{161, 109, 104, 251, 203, 201, 71, 130, 104, 230, 33, 36, 56, 198, 50, 50, 199, 249, 123, 250, 88, 225, 30, 132, 39, 84, 43, 43, 30, 5, 155, 237, 233, 173, 58, 31, 188, 249, 30, 32, 174, 141, 75, 145, 196, 224, 81, 162, 234, 186, 23, 98, 45, 247, 62, 79, 165, 132, 137, 228, 50, 32, 67, 99},
	}
	result := ssz.ConstructProof(hashFn, count, limit, leafIndexer, index)
	assert.Equal(t, len(expected), len(result))
	for i, v := range expected {
		assert.DeepEqual(t, result[i], v)
	}
}

func TestDepthOfOne(t *testing.T) {
	assert.Equal(t, uint8(0), ssz.Depth(1))
}

func TestMerkleizeAndProof_LeafLengths(t *testing.T) {
	pair := func(a, b [64]byte) [64]byte {
		var input [128]byte
		copy(input[:64], a[:])
		copy(input[64:], b[:])
		return sha3.Sum512(input[:])
	}
	for _, lengths := range []struct {
		name  string
		sizes []int
	}{
		{"full", []int{64}},
		{"short", []int{4}},
		{"mixed", []int{64, 0, 1, 63, 4, 64, 17, 8}},
	} {
		for _, limit := range []int{1, 2, 3, 4, 7, 8, 15, 16, 17, 31, 32, 33, 65} {
			for count := 0; count <= limit; count++ {
				t.Run(fmt.Sprintf("%s/limit=%d/count=%d", lengths.name, limit, count), func(t *testing.T) {
					leaves := make([][]byte, count)
					width := 1
					for width < limit {
						width *= 2
					}
					layer := make([][64]byte, width)
					for i := range leaves {
						leaves[i] = make([]byte, lengths.sizes[i%len(lengths.sizes)])
						for j := range leaves[i] {
							leaves[i][j] = byte(i + j + 1)
						}
						copy(layer[i][:], leaves[i])
					}
					// Build the expected tree independently, with explicit zero padding.
					for len(layer) > 1 {
						next := make([][64]byte, len(layer)/2)
						for i := range next {
							next[i] = pair(layer[2*i], layer[2*i+1])
						}
						layer = next
					}
					want := layer[0]
					hasher := ssz.NewHasherFunc(sha3.Sum512)
					leaf := func(i uint64) []byte { return leaves[i] }
					got := ssz.Merkleize(hasher, uint64(count), uint64(limit), leaf)
					assert.Equal(t, want, got, "merkle root differs")
					for index := 0; index < limit; index++ {
						var root [64]byte
						if index < count {
							copy(root[:], leaves[index])
						}
						proof := ssz.ConstructProof(hasher, uint64(count), uint64(limit), leaf, uint64(index))
						for depth, sibling := range proof {
							if (index>>depth)&1 == 0 {
								root = pair(root, sibling)
							} else {
								root = pair(sibling, root)
							}
						}
						if root != want {
							t.Errorf("proof for index %d does not reconstruct the root", index)
						}
					}
				})
			}
		}
	}
}

func TestMerkleizeVector_DoesNotWriteIntoCallerArray(t *testing.T) {
	leaves := make([][64]byte, 4)
	for i := range leaves {
		leaves[i][0] = byte(i + 1)
	}
	fourth := leaves[3]
	got := ssz.MerkleizeVector(leaves[:3], 4)
	assert.Equal(t, fourth, leaves[3], "padding must not overwrite the caller's spare capacity")
	padded := make([][64]byte, 4)
	copy(padded, leaves[:3])
	assert.Equal(t, ssz.MerkleizeVector(padded, 4), got)
}
