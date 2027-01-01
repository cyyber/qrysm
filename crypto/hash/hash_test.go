package hash_test

import (
	"encoding/hex"
	"testing"

	fuzz "github.com/google/gofuzz"
	"github.com/theQRL/qrysm/crypto/hash"
	qrysmpb "github.com/theQRL/qrysm/proto/qrysm/v1alpha1"
	pb "github.com/theQRL/qrysm/proto/testing"
	"github.com/theQRL/qrysm/testing/assert"
	"github.com/theQRL/qrysm/testing/require"
)

func TestHash(t *testing.T) {
	hashOf0 := [32]byte{110, 52, 11, 156, 255, 179, 122, 152, 156, 165, 68, 230, 187, 120, 10, 44, 120, 144, 29, 63, 179, 55, 56, 118, 133, 17, 163, 6, 23, 175, 160, 29}
	h := hash.Hash([]byte{0})
	assert.Equal(t, hashOf0, h)

	hashOf1 := [32]byte{75, 245, 18, 47, 52, 69, 84, 197, 59, 222, 46, 187, 140, 210, 183, 227, 209, 96, 10, 214, 49, 195, 133, 165, 215, 204, 226, 60, 119, 133, 69, 154}
	h = hash.Hash([]byte{1})
	assert.Equal(t, hashOf1, h)
	assert.Equal(t, false, hashOf0 == hashOf1)
}

func TestHash512_SHA3_512(t *testing.T) {
	got := hash.Hash512([]byte("abc"))
	require.Equal(t, "b751850b1a57168a5693cd924b6b096e08f621827444f70d884f5d0240d2712e10e116e9192af3c91a7ec57647e3934057340b4cf408d5a56592f8274eec53f0", hex.EncodeToString(got[:]))
}

func BenchmarkHash(b *testing.B) {
	for b.Loop() {
		hash.Hash([]byte("abc"))
	}
}

func TestHashProto(t *testing.T) {
	msg1 := &pb.Puzzle{
		Challenge: "hello",
	}
	msg2 := &pb.Puzzle{
		Challenge: "hello",
	}
	h1, err := hash.Proto(msg1)
	require.NoError(t, err)
	h2, err := hash.Proto(msg2)
	require.NoError(t, err)
	assert.Equal(t, h1, h2)
	// Puzzle.challenge is a length-delimited field with field number 1.
	assert.Equal(t, hash.Hash512([]byte("\x0a\x05hello")), h1)
}

func TestHashProtoFuzz(t *testing.T) {
	f := fuzz.New().NilChance(.2)
	defer func(tt *testing.T) {
		if r := recover(); r != nil {
			t.Log("cannot hash nil proto")
		}
	}(t)

	for range 1000 {
		msg := &pb.AddressBook{}
		f.Fuzz(msg)
		_, err := hash.Proto(msg)
		_ = err
	}
}

func BenchmarkHashProto(b *testing.B) {
	att := &qrysmpb.Attestation{
		AggregationBits: nil,
		Data: &qrysmpb.AttestationData{
			Slot:            5,
			CommitteeIndex:  3,
			BeaconBlockRoot: []byte{},
			Source:          nil,
			Target:          nil,
		},
		Signatures: nil,
	}

	for b.Loop() {
		if _, err := hash.Proto(att); err != nil {
			b.Log(err)
		}
	}
}
