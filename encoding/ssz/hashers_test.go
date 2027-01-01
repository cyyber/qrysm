package ssz_test

import (
	"testing"

	"github.com/theQRL/qrysm/crypto/hash"
	"github.com/theQRL/qrysm/encoding/ssz"
	"github.com/theQRL/qrysm/testing/assert"
)

func TestHash(t *testing.T) {
	byteSlice := []byte{1, 2, 3, 4, 5, 6, 7, 8, 9}
	hasher := ssz.NewHasherFunc(hash.CustomSHA3_512Hasher())
	expected := [64]byte{31, 176, 206, 173, 166, 203, 227, 128, 152, 143, 45, 60, 33, 18, 47, 222, 151, 106, 72, 65, 167, 148, 148, 239, 25, 172, 6, 40, 235, 14, 193, 209, 198, 129, 224, 194, 75, 72, 120, 76, 214, 172, 16, 1, 116, 51, 201, 228, 188, 212, 99, 39, 174, 9, 27, 175, 239, 165, 157, 39, 37, 155, 172, 124}
	result := hasher.Hash(byteSlice)
	assert.Equal(t, expected, result)
}

func TestCombi(t *testing.T) {
	byteSlice1 := [64]byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32}
	byteSlice2 := [64]byte{32, 31, 30, 29, 28, 27, 26, 25, 24, 23, 22, 21, 20, 19, 18, 17, 16, 15, 14, 13, 12, 11, 10, 9, 8, 7, 6, 5, 4, 3, 2, 1}
	hasher := ssz.NewHasherFunc(hash.CustomSHA3_512Hasher())
	expected := [64]byte{40, 229, 77, 191, 72, 203, 141, 230, 1, 92, 46, 11, 201, 110, 59, 152, 183, 115, 174, 52, 65, 234, 186, 224, 202, 189, 212, 69, 46, 139, 42, 165, 147, 156, 255, 133, 200, 241, 237, 209, 1, 100, 181, 200, 105, 212, 153, 82, 147, 162, 121, 181, 213, 21, 250, 68, 92, 11, 191, 243, 221, 213, 27, 149}
	result := hasher.Combi(byteSlice1, byteSlice2)
	assert.Equal(t, expected, result)
}

func TestMixIn(t *testing.T) {
	byteSlice := [64]byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32}
	intToAdd := uint64(33)
	hasher := ssz.NewHasherFunc(hash.CustomSHA3_512Hasher())
	expected := [64]byte{225, 15, 31, 249, 221, 212, 127, 89, 246, 182, 88, 2, 78, 251, 73, 201, 197, 104, 219, 47, 141, 137, 6, 172, 223, 118, 145, 207, 50, 216, 44, 117, 39, 197, 58, 31, 200, 7, 64, 207, 51, 46, 42, 202, 138, 89, 198, 236, 117, 4, 61, 149, 90, 92, 160, 72, 142, 223, 9, 142, 98, 38, 237, 244}
	result := hasher.MixIn(byteSlice, intToAdd)
	assert.Equal(t, expected, result)
}
