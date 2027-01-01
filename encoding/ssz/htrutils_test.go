package ssz_test

import (
	"reflect"
	"testing"

	fieldparams "github.com/theQRL/qrysm/config/fieldparams"
	"github.com/theQRL/qrysm/crypto/hash/htr"
	"github.com/theQRL/qrysm/encoding/ssz"
	enginev1 "github.com/theQRL/qrysm/proto/engine/v1"
	qrysmpb "github.com/theQRL/qrysm/proto/qrysm/v1alpha1"
	"github.com/theQRL/qrysm/testing/assert"
	"github.com/theQRL/qrysm/testing/require"
)

func TestUint64Root(t *testing.T) {
	uintVal := uint64(1234567890)
	expected := [64]byte{210, 2, 150, 73, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}

	result := ssz.Uint64Root(uintVal)
	assert.Equal(t, expected, result)
}

func TestForkRoot(t *testing.T) {
	testFork := qrysmpb.Fork{
		PreviousVersion: []byte{123},
		CurrentVersion:  []byte{124},
		Epoch:           1234567890,
	}
	expected := [64]byte{111, 7, 202, 84, 19, 210, 12, 246, 215, 81, 133, 174, 128, 245, 106, 86, 29, 219, 23, 231, 162, 232, 149, 76, 201, 201, 179, 158, 226, 178, 232, 225, 224, 2, 76, 167, 88, 11, 231, 136, 82, 143, 157, 240, 217, 247, 65, 152, 7, 105, 67, 168, 55, 145, 39, 180, 2, 229, 189, 186, 5, 157, 74, 143}

	result, err := ssz.ForkRoot(&testFork)
	require.NoError(t, err)
	assert.Equal(t, expected, result)
}

func TestCheckPointRoot(t *testing.T) {
	testCheckpoint := qrysmpb.Checkpoint{
		Epoch: 1234567890,
		Root:  []byte{222},
	}
	expected := [64]byte{145, 214, 240, 63, 182, 98, 176, 43, 160, 124, 21, 169, 47, 145, 196, 251, 223, 42, 225, 101, 153, 255, 76, 136, 77, 242, 116, 255, 70, 35, 163, 148, 221, 27, 250, 97, 50, 81, 63, 77, 135, 45, 116, 24, 237, 87, 85, 25, 17, 184, 116, 217, 247, 6, 131, 226, 139, 141, 247, 199, 187, 155, 165, 24}

	result, err := ssz.CheckpointRoot(&testCheckpoint)
	require.NoError(t, err)
	assert.Equal(t, expected, result)
}

func TestByteArrayRootWithLimit(t *testing.T) {
	testHistoricalRoots := [][]byte{{123}, {234}}
	expected := [64]byte{178, 61, 254, 193, 248, 4, 255, 241, 66, 73, 243, 64, 36, 253, 66, 136, 14, 11, 176, 201, 104, 214, 45, 100, 137, 62, 241, 54, 159, 47, 166, 193, 188, 83, 164, 142, 8, 69, 146, 191, 213, 218, 160, 106, 66, 164, 251, 69, 32, 118, 142, 61, 20, 140, 41, 105, 30, 249, 23, 25, 138, 216, 63, 97}

	result, err := ssz.ByteArrayRootWithLimit(testHistoricalRoots, 16777216)
	require.NoError(t, err)
	assert.Equal(t, expected, result)
}

func TestSlashingsRoot(t *testing.T) {
	testSlashingsRoot := []uint64{123, 234}
	expected := [64]byte{123, 0, 0, 0, 0, 0, 0, 0, 234, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}

	result, err := ssz.SlashingsRoot(testSlashingsRoot)
	require.NoError(t, err)
	assert.Equal(t, expected, result)
}

func TestTransactionsRoot(t *testing.T) {
	tests := []struct {
		name    string
		txs     [][]byte
		want    [64]byte
		wantErr bool
	}{
		{
			name: "nil",
			txs:  nil,
			want: [64]byte{46, 219, 126, 33, 191, 52, 205, 4, 235, 61, 252, 154, 228, 146, 38, 22, 147, 69, 135, 41, 159, 130, 35, 37, 26, 91, 100, 33, 13, 35, 44, 74, 186, 56, 148, 150, 178, 4, 151, 217, 41, 199, 247, 242, 30, 62, 253, 8, 56, 98, 24, 101, 156, 81, 151, 53, 192, 45, 92, 144, 77, 2, 132, 22},
		},
		{
			name: "empty",
			txs:  [][]byte{},
			want: [64]byte{46, 219, 126, 33, 191, 52, 205, 4, 235, 61, 252, 154, 228, 146, 38, 22, 147, 69, 135, 41, 159, 130, 35, 37, 26, 91, 100, 33, 13, 35, 44, 74, 186, 56, 148, 150, 178, 4, 151, 217, 41, 199, 247, 242, 30, 62, 253, 8, 56, 98, 24, 101, 156, 81, 151, 53, 192, 45, 92, 144, 77, 2, 132, 22},
		},
		{
			name: "one tx",
			txs:  [][]byte{{1, 2, 3}},
			want: [64]byte{46, 103, 186, 198, 213, 66, 189, 185, 74, 180, 155, 31, 38, 88, 170, 237, 1, 177, 181, 194, 61, 229, 5, 7, 200, 253, 148, 14, 135, 253, 185, 186, 187, 113, 87, 176, 151, 218, 34, 171, 53, 9, 109, 39, 220, 36, 55, 2, 63, 179, 81, 71, 6, 129, 191, 252, 38, 161, 173, 6, 201, 241, 110, 16},
		},
		{
			name: "empty and nonempty transactions",
			txs:  [][]byte{nil, {1, 2, 3}, {}},
			want: [64]byte{145, 215, 12, 161, 228, 91, 22, 47, 83, 194, 140, 233, 57, 2, 247, 44, 228, 17, 16, 5, 118, 164, 166, 231, 117, 109, 69, 55, 45, 98, 207, 165, 153, 129, 200, 183, 102, 95, 5, 16, 161, 7, 189, 7, 196, 168, 225, 124, 50, 78, 192, 200, 216, 10, 227, 217, 9, 232, 21, 168, 231, 142, 40, 37},
		},
		{
			name: "max txs",
			txs: func() [][]byte {
				var txs [][]byte
				for range fieldparams.MaxTxsPerPayloadLength {
					txs = append(txs, []byte{})
				}
				return txs
			}(),
			want: [64]byte{78, 119, 82, 22, 166, 1, 79, 61, 182, 240, 55, 21, 154, 71, 234, 13, 147, 122, 33, 122, 203, 91, 203, 127, 31, 176, 57, 45, 151, 246, 125, 44, 170, 46, 253, 172, 78, 35, 168, 154, 40, 80, 250, 15, 236, 118, 167, 36, 154, 40, 213, 179, 125, 86, 218, 0, 247, 70, 174, 89, 28, 226, 152, 219},
		},
		{
			name: "exceed max txs",
			txs: func() [][]byte {
				var txs [][]byte
				for range fieldparams.MaxTxsPerPayloadLength + 1 {
					txs = append(txs, []byte{})
				}
				return txs
			}(),
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ssz.TransactionsRoot(tt.txs)
			if (err != nil) != tt.wantErr {
				t.Errorf("TransactionsRoot() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("TransactionsRoot() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPackByChunk_SingleList(t *testing.T) {
	tests := []struct {
		name  string
		input []byte
		want  [][64]byte
	}{
		{
			name:  "nil",
			input: nil,
			want:  [][64]byte{{}},
		},
		{
			name:  "empty",
			input: []byte{},
			want:  [][64]byte{{}},
		},
		{
			name:  "one",
			input: []byte{1},
			want:  [][64]byte{{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}},
		},
		{
			name:  "one, two",
			input: []byte{1, 2},
			want:  [][64]byte{{1, 2, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ssz.PackByChunk([][]byte{tt.input})
			require.NoError(t, err)
			require.DeepSSZEqual(t, tt.want, got)
		})
	}
}

func TestWithdrawalRoot(t *testing.T) {
	tests := []struct {
		name  string
		input *enginev1.Withdrawal
		want  [64]byte
	}{
		{
			name:  "nil",
			input: nil,
			want:  [64]byte{0xdd, 0x07, 0xe8, 0x40, 0x01, 0xf5, 0x47, 0xf0, 0x01, 0xe4, 0xe0, 0x24, 0xb0, 0xb7, 0xe1, 0x77, 0xa6, 0xd3, 0x60, 0x55, 0xfe, 0x05, 0xec, 0x43, 0x0e, 0x21, 0x27, 0x54, 0xaa, 0x31, 0x8c, 0x82, 0xfb, 0x1c, 0x49, 0xb6, 0x16, 0xad, 0x12, 0x01, 0x39, 0xf9, 0xef, 0xba, 0xac, 0xb2, 0x0c, 0xef, 0x7c, 0x43, 0x91, 0x95, 0x35, 0xb4, 0xcf, 0x32, 0xa5, 0x9e, 0x9b, 0x1c, 0xb1, 0xcc, 0xd3, 0xfd},
		},
		{
			name: "empty",
			input: &enginev1.Withdrawal{
				Address: make([]byte, 64),
			},
			want: [64]byte{0xdd, 0x07, 0xe8, 0x40, 0x01, 0xf5, 0x47, 0xf0, 0x01, 0xe4, 0xe0, 0x24, 0xb0, 0xb7, 0xe1, 0x77, 0xa6, 0xd3, 0x60, 0x55, 0xfe, 0x05, 0xec, 0x43, 0x0e, 0x21, 0x27, 0x54, 0xaa, 0x31, 0x8c, 0x82, 0xfb, 0x1c, 0x49, 0xb6, 0x16, 0xad, 0x12, 0x01, 0x39, 0xf9, 0xef, 0xba, 0xac, 0xb2, 0x0c, 0xef, 0x7c, 0x43, 0x91, 0x95, 0x35, 0xb4, 0xcf, 0x32, 0xa5, 0x9e, 0x9b, 0x1c, 0xb1, 0xcc, 0xd3, 0xfd},
		},
		{
			name: "non-empty",
			input: &enginev1.Withdrawal{
				Index:          123,
				ValidatorIndex: 123123,
				Address: []byte{
					1, 2, 3, 4, 5, 6, 7, 8,
					9, 0, 1, 2, 3, 4, 5, 6,
					7, 8, 9, 0, 1, 2, 3, 4,
					5, 6, 7, 8, 9, 0, 1, 2,
					3, 4, 5, 6, 7, 8, 9, 0,
					1, 2, 3, 4, 5, 6, 7, 8,
					9, 0, 1, 2, 3, 4, 5, 6,
					7, 8, 9, 0, 1, 2, 3, 4,
				},
				Amount: 50,
			},
			want: [64]byte{0xce, 0x0a, 0x8e, 0x10, 0x06, 0x32, 0x67, 0x31, 0xd3, 0x7c, 0x40, 0x24, 0x0f, 0x03, 0x22, 0x63, 0x6d, 0xd1, 0xd8, 0xf1, 0x2b, 0x58, 0x49, 0xf2, 0x66, 0xd5, 0x49, 0x0a, 0xc0, 0xd6, 0x9b, 0x40, 0x8d, 0xd3, 0x33, 0x6c, 0xca, 0x3f, 0x02, 0x6b, 0x6e, 0xf4, 0x84, 0x04, 0x5a, 0x92, 0xb8, 0x71, 0xfa, 0x7e, 0x29, 0x6a, 0xad, 0x75, 0xda, 0x67, 0xf0, 0xd6, 0x67, 0x6f, 0xd2, 0x7c, 0x46, 0xf0},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ssz.WithdrawalRoot(tt.input)
			require.NoError(t, err)
			require.DeepSSZEqual(t, tt.want, got)
		})
	}
}

func TestWithrawalSliceRoot(t *testing.T) {
	tests := []struct {
		name  string
		input []*enginev1.Withdrawal
		want  [64]byte
	}{
		{
			name:  "empty",
			input: make([]*enginev1.Withdrawal, 0),
			want:  [64]byte{0xda, 0x2e, 0x77, 0xc7, 0x9d, 0x85, 0x52, 0xb5, 0x60, 0x68, 0x74, 0xbf, 0x5a, 0xc9, 0xbf, 0xb7, 0x16, 0x63, 0xca, 0x4a, 0x77, 0x70, 0xf9, 0x31, 0x3c, 0xac, 0x0a, 0x2f, 0x70, 0xb5, 0xb0, 0xa8, 0x2a, 0x60, 0x01, 0x61, 0xad, 0x45, 0x5b, 0x44, 0x54, 0x40, 0x8b, 0x79, 0x5a, 0x03, 0xbf, 0x45, 0x81, 0xe6, 0x61, 0xa1, 0x37, 0x88, 0xa1, 0xaf, 0x90, 0x13, 0x8c, 0x7d, 0x24, 0x00, 0x69, 0xc8},
		},
		{
			name: "non-empty",
			input: []*enginev1.Withdrawal{{
				Index:          123,
				ValidatorIndex: 123123,
				Address: []byte{
					1, 2, 3, 4, 5, 6, 7, 8,
					9, 0, 1, 2, 3, 4, 5, 6,
					7, 8, 9, 0, 1, 2, 3, 4,
					5, 6, 7, 8, 9, 0, 1, 2,
					3, 4, 5, 6, 7, 8, 9, 0,
					1, 2, 3, 4, 5, 6, 7, 8,
					9, 0, 1, 2, 3, 4, 5, 6,
					7, 8, 9, 0, 1, 2, 3, 4,
				},
				Amount: 50,
			},
			},
			want: [64]byte{0xec, 0xb9, 0x5e, 0x83, 0xdd, 0xd1, 0xe4, 0x3c, 0x98, 0x8b, 0x41, 0x1e, 0x2a, 0xd6, 0xc2, 0xcf, 0xdd, 0x44, 0x0f, 0x1a, 0xc5, 0x0e, 0x20, 0xe7, 0x36, 0x97, 0xb1, 0xc8, 0x77, 0x57, 0xe0, 0x26, 0x64, 0xd8, 0xf5, 0xd5, 0x85, 0xe2, 0x00, 0x75, 0xb7, 0x3a, 0xd0, 0x7b, 0x44, 0xea, 0x7e, 0x35, 0x67, 0x91, 0xbc, 0x89, 0xba, 0xe4, 0x57, 0xc3, 0x67, 0x81, 0x0a, 0xaa, 0x88, 0xfd, 0x11, 0xe7},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ssz.WithdrawalSliceRoot(tt.input, 16)
			require.NoError(t, err)
			require.DeepSSZEqual(t, tt.want, got)
		})
	}
}

func TestSlashingsRoot_RejectsOverLength(t *testing.T) {
	full := make([]uint64, fieldparams.SlashingsLength)
	for i := range full {
		full[i] = uint64(i)
	}
	want, err := ssz.SlashingsRoot(full)
	require.NoError(t, err)
	_, err = ssz.SlashingsRoot(append(append([]uint64{}, full...), 0xdeadbeef))
	assert.ErrorContains(t, "exceeds vector length", err)

	hh := htr.NewHasher()
	idx := hh.Index()
	for _, v := range full {
		htr.AppendUint(hh, v)
	}
	hh.Merkleize(idx)
	got, err := hh.HashRoot()
	require.NoError(t, err)
	assert.Equal(t, got, want)
}
