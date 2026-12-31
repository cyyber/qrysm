package interop_test

import (
	"math"
	"os"
	"testing"

	"github.com/bazelbuild/rules_go/go/tools/bazel"
	"github.com/go-yaml/yaml"
	"github.com/theQRL/go-qrl/common/hexutil"
	"github.com/theQRL/qrysm/runtime/interop"
	"github.com/theQRL/qrysm/testing/assert"
	"github.com/theQRL/qrysm/testing/require"
)

type TestCase struct {
	Seed string `yaml:"seed"`
}

type KeyTest struct {
	TestCases []*TestCase `yaml:"test_cases"`
}

func TestKeyGenerator(t *testing.T) {
	path, err := bazel.Runfile("keygen_test_vector.yaml")
	require.NoError(t, err)
	file, err := os.ReadFile(path)
	require.NoError(t, err)
	testCases := &KeyTest{}
	require.NoError(t, yaml.Unmarshal(file, testCases))
	seeds, _, err := interop.DeterministicallyGenerateKeys(0, 100)
	require.NoError(t, err)
	// Reference seeds use hashlib.shake_256(i.to_bytes(32, "little")).digest(48).
	require.Equal(t, len(seeds), len(testCases.TestCases))
	for i, s := range seeds {
		hexSeed := testCases.TestCases[i].Seed
		nKey, err := hexutil.Decode("0x" + hexSeed)
		if err != nil {
			t.Error(err)
			continue
		}
		assert.DeepEqual(t, s.Marshal(), nKey)
	}
}

func TestInteropKeyHighIndex(t *testing.T) {
	// The validator index uses all 64 bits, even when the low 32 bits are zero.
	keys, _, err := interop.DeterministicallyGenerateKeys(1<<32, 1)
	require.NoError(t, err)
	require.Equal(t, "0x9e714c4a7d25f7b6593ec7eb32a552c3cba681d2b19ec015d36b48f5463438db1388abf395bfe419374766b1087da1f1", hexutil.Encode(keys[0].Marshal()))
}

func TestInteropKeyIndexRange(t *testing.T) {
	keys, _, err := interop.DeterministicallyGenerateKeys(math.MaxUint64, 1)
	require.NoError(t, err)
	require.NotNil(t, keys[0])
	_, _, err = interop.DeterministicallyGenerateKeys(math.MaxUint64, 2)
	require.ErrorContains(t, "validator index range overflows", err)
}
