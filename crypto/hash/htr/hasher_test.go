package htr

import (
	"encoding/hex"
	"testing"

	"github.com/theQRL/qrysm/testing/require"
)

func rootHex(t *testing.T, h *Hasher) string {
	root, err := h.HashRoot()
	require.NoError(t, err)
	return hex.EncodeToString(root[:])
}

// container hashes an object with one field of every kind that sszgen writes
// code for, the way the generated code does.
type container struct{}

func (c *container) HashTreeRoot() ([ChunkSize]byte, error) {
	return HashWithDefaultHasher(c)
}

func (*container) HashTreeRootWith(hh *Hasher) error {
	indx := hh.Index()

	// uint64
	PutUint(hh, uint64(0x0102030405060708))

	// bool
	hh.PutBool(true)

	// A vector of 48 bytes: one padded chunk.
	hh.PutBytes(seq(48, 0))

	// A vector of 64 bytes: one chunk.
	hh.PutBytes(seq(64, 0))

	// A vector of 2592 bytes: 41 chunks.
	hh.PutBytes(seq(2592, 0))

	// A list of at most 1024 uint64 with 11 items.
	{
		subIndx := hh.Index()
		for i := uint64(1); i <= 11; i++ {
			AppendUint(hh, i)
		}
		hh.FillUpToChunk()
		hh.MerkleizeWithMixin(subIndx, 11, CalculateLimit(1024, 11, 8))
	}

	// A list of at most 1000 bytes with 100 bytes.
	{
		elemIndx := hh.Index()
		hh.AppendBytesPadded(seq(100, 0))
		hh.MerkleizeWithMixin(elemIndx, 100, (1000+63)/64)
	}

	// A list of at most 2048 bits with 77 bits, every third one set.
	bitlist, err := hex.DecodeString("49922449922449922429")
	if err != nil {
		return err
	}
	hh.PutBitlist(bitlist, 2048)

	// A list of at most 16 vectors of 64 bytes with 3 items.
	{
		subIndx := hh.Index()
		for i := range 3 {
			hh.Append(seq(64, i))
		}
		hh.MerkleizeWithMixin(subIndx, 3, 16)
	}

	hh.Merkleize(indx)
	return nil
}

func TestHasher_KnownAnswers(t *testing.T) {
	tests := []struct {
		name string
		put  func(hh *Hasher)
		want string
	}{
		{
			name: "vector of 48 bytes",
			put:  func(hh *Hasher) { hh.PutBytes(seq(48, 0)) },
			want: "000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f202122232425262728292a2b2c2d2e2f00000000000000000000000000000000",
		},
		{
			name: "vector of 2592 bytes",
			put:  func(hh *Hasher) { hh.PutBytes(seq(2592, 0)) },
			want: "a4db38129899ed9441ecdb337fac1969a43e489c3936a88ccdc7ac448f83d456f9ae7c1eb2fb40a6b594aed4aaa382da14855401a8cf751e516e45e4c5b0d0b0",
		},
		{
			name: "list of uint64",
			put: func(hh *Hasher) {
				indx := hh.Index()
				for i := uint64(1); i <= 11; i++ {
					AppendUint(hh, i)
				}
				hh.FillUpToChunk()
				hh.MerkleizeWithMixin(indx, 11, CalculateLimit(1024, 11, 8))
			},
			want: "8e7aa01a447569199c684e03d4486a40816459ec0fab5016444869027b6407956b19edf86fedb16aaf6d9331c0570083893aee4f8ad2ad3280a543d00397cdfa",
		},
		{
			name: "empty list of uint64",
			put: func(hh *Hasher) {
				indx := hh.Index()
				hh.FillUpToChunk()
				hh.MerkleizeWithMixin(indx, 0, CalculateLimit(1024, 0, 8))
			},
			want: "0866b5de19b12b71a697bfdafc50b34eeb85cf813eea5088afb9cd881c2ad0d74e501cf0112e81e3d0a9e95c04c22a0303d3f8c2eed4ab7bfcf9401e30587e58",
		},
		{
			name: "list of bytes",
			put: func(hh *Hasher) {
				indx := hh.Index()
				hh.AppendBytesPadded(seq(100, 0))
				hh.MerkleizeWithMixin(indx, 100, (1000+63)/64)
			},
			want: "17291c0285b2c8e442a51d8d7323f58da0bb82735bcff188ce866641c3995e91880103d47844548a92a357fde053915116669c0658fd487421c22d9138f3cf80",
		},
		{
			name: "bitlist",
			put: func(hh *Hasher) {
				bitlist, err := hex.DecodeString("49922449922449922429")
				require.NoError(t, err)
				hh.PutBitlist(bitlist, 2048)
			},
			want: "2c5875a7ae0407b1eaa0828140dc3ce79a22ad138fedbe09c4a05a4b54038ed7062645fb734f71cfeea1db7aca65b02e606a96975e2ab6895b8225a07db4b549",
		},
		{
			name: "empty bitlist",
			put:  func(hh *Hasher) { hh.PutBitlist([]byte{1}, 2048) },
			want: "c9714f6a59ece7aafb5eb21ed784ba1295f717898bf43a344e7c3d5c11783ce1e428b6d26e796a2692eb3655fdaf30d8b71b569fa65bc960eff689cee7a22e37",
		},
		{
			name: "list of vectors of 64 bytes",
			put: func(hh *Hasher) {
				indx := hh.Index()
				for i := range 3 {
					hh.Append(seq(64, i))
				}
				hh.MerkleizeWithMixin(indx, 3, 16)
			},
			want: "082c44251d079af52e6263d84ec5184928d80a46d80835982898984554719dad6b5c92c7de914aaf57f9db4ab301b52e3aef486e0ccee35f7d60f7e56e636329",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hh := NewHasher()
			tt.put(hh)
			require.Equal(t, tt.want, rootHex(t, hh))
		})
	}
}

func TestHasher_Container(t *testing.T) {
	root, err := (&container{}).HashTreeRoot()
	require.NoError(t, err)
	require.Equal(t, "b480de916e1be9010981192d8f5a5b8a72393343442105e74c13a55aab29c2696b9d49126f37365b2df4cdd413df73dcc9cfc1ab1caa4bfc93d28a084ab05c3f", hex.EncodeToString(root[:]))

	// The pool hands out a hasher that was used before. The root is the same.
	again, err := (&container{}).HashTreeRoot()
	require.NoError(t, err)
	require.Equal(t, root, again)
}

func TestHasher_PutUint(t *testing.T) {
	type slot uint64
	tests := []struct {
		name string
		put  func(hh *Hasher)
		want []byte
	}{
		{"uint8", func(hh *Hasher) { PutUint(hh, uint8(0xab)) }, []byte{0xab}},
		{"uint16", func(hh *Hasher) { PutUint(hh, uint16(0xabcd)) }, []byte{0xcd, 0xab}},
		{"uint32", func(hh *Hasher) { PutUint(hh, uint32(0x01020304)) }, []byte{4, 3, 2, 1}},
		{"uint64", func(hh *Hasher) { hh.PutUint64(0x0102030405060708) }, []byte{8, 7, 6, 5, 4, 3, 2, 1}},
		{"named uint64", func(hh *Hasher) { PutUint(hh, slot(0x0102030405060708)) }, []byte{8, 7, 6, 5, 4, 3, 2, 1}},
		{"false", func(hh *Hasher) { hh.PutBool(false) }, nil},
		{"true", func(hh *Hasher) { hh.PutBool(true) }, []byte{1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hh := NewHasher()
			tt.put(hh)
			var want [ChunkSize]byte
			copy(want[:], tt.want)
			got, err := hh.HashRoot()
			require.NoError(t, err)
			require.Equal(t, want, got)
		})
	}
}

func TestHasher_AppendUint(t *testing.T) {
	hh := NewHasher()
	AppendUint(hh, uint8(1))
	AppendUint(hh, uint16(0x0302))
	AppendUint(hh, uint32(0x07060504))
	AppendUint(hh, uint64(0x0f0e0d0c0b0a0908))
	require.Equal(t, 15, hh.Index())
	hh.FillUpToChunk()
	var want [ChunkSize]byte
	for i := range 15 {
		want[i] = byte(i + 1)
	}
	got, err := hh.HashRoot()
	require.NoError(t, err)
	require.Equal(t, want, got)
}

func TestHasher_HashRoot_NeedsOneChunk(t *testing.T) {
	hh := NewHasher()
	_, err := hh.HashRoot()
	require.ErrorIs(t, err, ErrRootSizeInvalid)
	hh.PutBool(true)
	hh.PutBool(true)
	_, err = hh.HashRoot()
	require.ErrorIs(t, err, ErrRootSizeInvalid)
	hh.Reset()
	require.Equal(t, 0, hh.Index())
}

func TestCalculateLimit(t *testing.T) {
	require.Equal(t, uint64(128), CalculateLimit(1024, 11, 8))
	require.Equal(t, uint64(1), CalculateLimit(1, 1, 8))
	require.Equal(t, uint64(2), CalculateLimit(9, 0, 8))
	require.Equal(t, uint64(1), CalculateLimit(0, 0, 8))
	require.Equal(t, uint64(7), CalculateLimit(0, 7, 8))
}
