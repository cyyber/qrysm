package signing

import (
	"bytes"
	"testing"

	"github.com/theQRL/go-qrl/common/hexutil"
	"github.com/theQRL/qrysm/consensus-types/primitives"
	qrysmpb "github.com/theQRL/qrysm/proto/qrysm/v1alpha1"
	"github.com/theQRL/qrysm/testing/assert"
	"github.com/theQRL/qrysm/testing/require"
)

func TestDomain_OK(t *testing.T) {
	state := &qrysmpb.BeaconStateZond{
		Fork: &qrysmpb.Fork{
			Epoch:           3,
			PreviousVersion: []byte{0, 0, 0, 2},
			CurrentVersion:  []byte{0, 0, 0, 3},
		},
	}
	tests := []struct {
		epoch      primitives.Epoch
		domainType [4]byte
		want       string
	}{
		{1, [4]byte{4}, "0xc0644cfc0a63003eb71fb2d7cf201630de411d717e764f0ac4caa7c8388e204a159ffb1df000532f336704b6ba2c619bbf9dc1c7113e398b069387d14cda3692"},
		{2, [4]byte{4}, "0xc0644cfc0a63003eb71fb2d7cf201630de411d717e764f0ac4caa7c8388e204a159ffb1df000532f336704b6ba2c619bbf9dc1c7113e398b069387d14cda3692"},
		{2, [4]byte{5}, "0x83258405d11466c87c1443b88121572f8144935c8027772641507d3f205ea18751267e9a87df6430370f18e1f47d07eff27ca2d853e06614212e420526f6b14d"},
		{3, [4]byte{4}, "0xf78f748be3eddd74800ae55c2b0fac75e6413e36c30ed246ece520a7d6f39ce39711d13452fe83d59cf9c5cf9bda9a26b0b076be2e3eac192cdaf9baf881059d"},
		{3, [4]byte{5}, "0xed25c0a901f6cd5596ecbd3d77d60c7b04b73ee5fc8d4e982fee946813836e86b481941a72981b7072528406a4dd17c7404c3b2062d957eb9bda9ef7967fe10c"},
	}
	for _, tt := range tests {
		got, err := Domain(state.Fork, tt.epoch, tt.domainType, nil)
		require.NoError(t, err)
		assert.Equal(t, tt.want, hexutil.Encode(got), "epoch %d, type %x", tt.epoch, tt.domainType)
	}
}

func TestDomainIncludesFullForkDataRoot(t *testing.T) {
	var root [64]byte
	typ := [4]byte{1, 2, 3, 4}
	original := domain(typ, root)
	// The previous encoding discarded these four bytes.
	for i := 60; i < len(root); i++ {
		changed := root
		changed[i] = 1
		if bytes.Equal(original, domain(typ, changed)) {
			t.Errorf("changing fork data root byte %d left the domain unchanged", i)
		}
	}
}
