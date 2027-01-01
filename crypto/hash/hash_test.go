package hash_test

import (
	"encoding/hex"
	"testing"

	fuzz "github.com/google/gofuzz"
	fieldparams "github.com/theQRL/qrysm/config/fieldparams"
	"github.com/theQRL/qrysm/crypto/hash"
	qrysmpb "github.com/theQRL/qrysm/proto/qrysm/v1alpha1"
	pb "github.com/theQRL/qrysm/proto/testing"
	"github.com/theQRL/qrysm/testing/assert"
	"github.com/theQRL/qrysm/testing/require"
)

func TestHash512_SHA3_512(t *testing.T) {
	for _, tc := range []struct{ input, digest string }{
		{"\x00", "7127aab211f82a18d06cf7578ff49d5089017944139aa60d8bee057811a15fb55a53887600a3eceba004de51105139f32506fe5b53e1913bfa6b32e716fe97da"},
		{"\x01", "c46af35fa4594a247543c33e52e17572f94c48d2bdc42e0a2e861b805a28820e762a493b9d2660247198bae31ac510903c282ee224f15003cfdfaf402a19cb91"},
		{"abc", "b751850b1a57168a5693cd924b6b096e08f621827444f70d884f5d0240d2712e10e116e9192af3c91a7ec57647e3934057340b4cf408d5a56592f8274eec53f0"},
	} {
		got := hash.Hash512([]byte(tc.input))
		require.Equal(t, tc.digest, hex.EncodeToString(got[:]), "input %x", tc.input)
	}
}

func TestFastSum64(t *testing.T) {
	require.Equal(t, uint64(0x8a16571a0b8551b7), hash.FastSum64([]byte("abc")))
}

func BenchmarkHash512(b *testing.B) {
	for b.Loop() {
		hash.Hash512([]byte("abc"))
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
		AggregationBits: []byte{0x03}, // One participant followed by the SSZ delimiter.
		Data: &qrysmpb.AttestationData{
			Slot:            5,
			CommitteeIndex:  3,
			BeaconBlockRoot: make([]byte, fieldparams.RootLength),
			Source:          &qrysmpb.Checkpoint{Root: make([]byte, fieldparams.RootLength)},
			Target:          &qrysmpb.Checkpoint{Root: make([]byte, fieldparams.RootLength)},
		},
		Signatures: [][]byte{make([]byte, fieldparams.MLDSA87SignatureLength)},
	}

	for b.Loop() {
		if _, err := hash.Proto(att); err != nil {
			b.Fatal(err)
		}
	}
}
