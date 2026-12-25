package eth

import (
	"context"

	"github.com/tenderly/net-nitro/go-ethereum/core"
	"github.com/tenderly/net-nitro/go-ethereum/core/state"
	"github.com/tenderly/net-nitro/go-ethereum/core/types"
	"github.com/tenderly/net-nitro/go-ethereum/core/vm"
	"github.com/tenderly/net-nitro/go-ethereum/eth/tracers"
	"github.com/tenderly/net-nitro/go-ethereum/ethdb"
)

func NewArbEthereum(
	blockchain *core.BlockChain,
	chainDb ethdb.Database,
) *Ethereum {
	eth := &Ethereum{
		blockchain: blockchain,
		chainDb:    chainDb,
	}
	eth.APIBackend = &EthAPIBackend{eth: eth}
	return eth
}

func (eth *Ethereum) StateAtTransaction(ctx context.Context, block *types.Block, txIndex int) (*types.Transaction, vm.BlockContext, *state.StateDB, tracers.StateReleaseFunc, error) {
	return eth.stateAtTransaction(ctx, block, txIndex)
}
