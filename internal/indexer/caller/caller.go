package caller

import (
	"context"
	"math/big"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/core/types"
)

type ChainBackend interface {
	bind.ContractTransactor
	bind.ContractCaller

	LogFetcher
	BlockFetcher
}

type LogFetcher interface {
	FilterLogs(ctx context.Context, q ethereum.FilterQuery) ([]types.Log, error)
}

type HeadFetcher interface {
	HeaderByNumber(ctx context.Context, blockNumber *big.Int) (*types.Header, error)
}

type BlockFetcher interface {
	BlockNumber(ctx context.Context) (uint64, error)
}
