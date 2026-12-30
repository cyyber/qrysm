package components

import (
	"context"
	"time"

	"github.com/theQRL/go-qrl/qrlclient"
	"github.com/theQRL/qrysm/io/file"
	"github.com/theQRL/qrysm/network"
	e2etypes "github.com/theQRL/qrysm/testing/endtoend/types"
)

// NetworkId is the ID of the QRL chain.
const NetworkId = 1337

const timeGapPerMiningTX = 250 * time.Millisecond

const KeystorePassword = ""

var _ e2etypes.ComponentRunner = (*BeaconNodeSet)(nil)
var _ e2etypes.MultipleComponentRunners = (*BeaconNodeSet)(nil)
var _ e2etypes.ComponentRunner = (*BeaconNode)(nil)

var _ e2etypes.MultipleComponentRunners = (*ProxySet)(nil)
var _ e2etypes.EngineProxy = (*Proxy)(nil)

// WaitForBlocks waits for a certain amount of blocks to be included before returning.
// The ctx is propagated into every web3 call so that caller cancellation (e.g.
// post test-cleanup) interrupts polling instead of hammering the EL node.
// (upstream PR #15703)
func WaitForBlocks(ctx context.Context, web3 *qrlclient.Client, blocksToWait uint64) error {
	block, err := web3.BlockByNumber(ctx, nil)
	if err != nil {
		return err
	}
	finishBlock := block.NumberU64() + blocksToWait

	for block.NumberU64() <= finishBlock {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		time.Sleep(timeGapPerMiningTX)

		block, err = web3.BlockByNumber(ctx, nil)
		if err != nil {
			return err
		}
	}
	return nil
}

func parseJWTSecretFromFile(jwtSecretFile string) ([]byte, error) {
	enc, err := file.ReadFileAsBytes(jwtSecretFile)
	if err != nil {
		return nil, err
	}
	return network.ParseJWTSecret(string(enc))
}
