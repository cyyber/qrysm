// Package hashutil includes all hash-function related helpers for Qrysm.
package hash

import (
	"crypto/sha3"
	"errors"
	"reflect"

	"github.com/minio/highwayhash"
	fastssz "github.com/prysmaticlabs/fastssz"
	"github.com/theQRL/qrysm/encoding/bytesutil"
	"google.golang.org/protobuf/proto"
)

// ErrNilProto can occur when attempting to hash a protobuf message that is nil
// or has nil objects within lists.
var ErrNilProto = errors.New("cannot hash a nil protobuf message")

// Hash512 returns the SHA3-512 checksum of the data. It is the hash of the SSZ
// hash tree and of the deposit tree, where two inputs with the same checksum
// must be infeasible to find.
func Hash512(data []byte) [64]byte {
	return sha3.Sum512(data)
}

// CustomSHA3_512Hasher returns the SHA3-512 function for SSZ and validator duties.
func CustomSHA3_512Hasher() func([]byte) [64]byte {
	return Hash512
}

// Proto hashes a protocol buffer message using SHA3-512.
func Proto(msg proto.Message) (result [64]byte, err error) {
	if msg == nil || reflect.ValueOf(msg).IsNil() {
		return [64]byte{}, ErrNilProto
	}
	var data []byte
	if m, ok := msg.(fastssz.Marshaler); ok {
		data, err = m.MarshalSSZ()
	} else {
		data, err = proto.Marshal(msg)
	}
	if err != nil {
		return [64]byte{}, err
	}
	return Hash512(data), nil
}

// Key used for FastSum64
var fastSumHashKey = bytesutil.ToBytes32([]byte("hash_fast_sum64_key"))

// FastSum64 returns a hash sum of the input data using highwayhash. This method is not secure, but
// may be used as a quick identifier for objects where collisions are acceptable.
func FastSum64(data []byte) uint64 {
	return highwayhash.Sum64(data, fastSumHashKey[:])
}
