package interop

import (
	"crypto/sha3"
	"encoding/binary"
	"math"
	"sync"

	"github.com/pkg/errors"
	"github.com/theQRL/qrysm/async"
	fieldparams "github.com/theQRL/qrysm/config/fieldparams"
	"github.com/theQRL/qrysm/crypto/ml_dsa_87"
)

// DeterministicallyGenerateKeys derives public test fixtures from validator indices.
// These predictable ML-DSA-87 keys are only for testing and interop networks.
func DeterministicallyGenerateKeys(startIndex, numKeys uint64) ([]ml_dsa_87.MLDSA87Key, []ml_dsa_87.PublicKey, error) {
	if numKeys != 0 && startIndex > math.MaxUint64-(numKeys-1) {
		return nil, nil, errors.New("validator index range overflows uint64")
	}
	mlDSA87Keys := make([]ml_dsa_87.MLDSA87Key, numKeys)
	pubKeys := make([]ml_dsa_87.PublicKey, numKeys)
	type keys struct {
		mlDSA87Keys []ml_dsa_87.MLDSA87Key
		publics     []ml_dsa_87.PublicKey
	}
	// lint:ignore uintcast -- this is safe because we can reasonably expect that the number of keys is less than max int64.
	results, err := async.Scatter(int(numKeys), func(offset int, entries int, _ *sync.RWMutex) (any, error) {
		dKeys, pubs, err := deterministicallyGenerateKeys(uint64(offset)+startIndex, uint64(entries))
		return &keys{mlDSA87Keys: dKeys, publics: pubs}, err
	})
	if err != nil {
		return nil, nil, errors.Wrap(err, "failed to generate keys")
	}
	for _, result := range results {
		if keysExtent, ok := result.Extent.(*keys); ok {
			copy(mlDSA87Keys[result.Offset:], keysExtent.mlDSA87Keys)
			copy(pubKeys[result.Offset:], keysExtent.publics)
		} else {
			return nil, nil, errors.New("extent not of expected type")
		}
	}
	return mlDSA87Keys, pubKeys, nil
}

func deterministicallyGenerateKeys(startIndex, numKeys uint64) ([]ml_dsa_87.MLDSA87Key, []ml_dsa_87.PublicKey, error) {
	mlDSA87Keys := make([]ml_dsa_87.MLDSA87Key, numKeys)
	pubKeys := make([]ml_dsa_87.PublicKey, numKeys)
	for i := range mlDSA87Keys {
		// Encode the full validator index as a 32-byte little-endian integer.
		var enc [32]byte
		binary.LittleEndian.PutUint64(enc[:], startIndex+uint64(i))
		seed := sha3.SumSHAKE256(enc[:], fieldparams.MLDSA87SeedLength)
		d, err := ml_dsa_87.SecretKeyFromSeed(seed)
		if err != nil {
			return nil, nil, err
		}
		mlDSA87Keys[i] = d
		pubKeys[i] = d.PublicKey()
	}
	return mlDSA87Keys, pubKeys, nil
}
