package caller

import (
	"context"
	"fmt"
	"math/big"

	multicallabi "github.com/elishazesdev/mv2mon/internal/indexer/abi/multicall"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind/v2"
	"github.com/ethereum/go-ethereum/common"
)

const MulticallAddress = "0xcA11bde05977b3631167028862bE2a173976CA11"

type Multicall3 struct {
	addr   common.Address
	caller multicallabi.MulticallCallerRaw
}

func NewMulticall3(caller bind.ContractCaller, addr common.Address) (*Multicall3, error) {
	if len(addr) == 0 {
		return nil, fmt.Errorf("empty addr")
	}

	c, err := multicallabi.NewMulticallCaller(addr, caller)
	if err != nil {
		return nil, err
	}

	return &Multicall3{
		addr:   addr,
		caller: multicallabi.MulticallCallerRaw{Contract: c},
	}, nil
}

func (m *Multicall3) Aggregate3(
	ctx context.Context,
	calls []multicallabi.Multicall3Call3,
	blockNumber *big.Int,
) ([]multicallabi.Multicall3Return, error) {
	if len(calls) == 0 {
		return nil, nil
	}

	opts := &bind.CallOpts{
		Context:     ctx,
		BlockNumber: blockNumber,
	}

	var out []interface{}

	err := m.caller.Call(opts, &out, "aggregate3", calls)
	if err != nil {
		return nil, fmt.Errorf("multicall aggregate3 failed: %w", err)
	}

	if len(out) == 0 {
		return nil, fmt.Errorf("empty response from aggregate3")
	}

	results := *abi.ConvertType(out[0], new([]multicallabi.Multicall3Return)).(*[]multicallabi.Multicall3Return)

	return results, nil
}
