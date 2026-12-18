package morphoblue

import (
	"context"
	"errors"
	"fmt"
	"math/big"

	"github.com/elishazesdev/mv2mon/internal/indexer/abi/morphoabi"
	multicallabi "github.com/elishazesdev/mv2mon/internal/indexer/abi/multicall"
	"github.com/elishazesdev/mv2mon/internal/indexer/caller"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type EventName string

const (
	CreateMarket EventName = "CreateMarket"
)

type ABIContainer struct {
	MorphoABI     *abi.ABI
	IrmABI        *abi.ABI
	Multicall3ABI *abi.ABI
}

type Decoder struct {
	cb     caller.ChainBackend
	topics map[EventName]common.Hash
	abis   *ABIContainer

	filterer *morphoabi.MorphoFilterer
}

type filtererAdapter struct{ caller.ChainBackend }

func (filtererAdapter) SubscribeFilterLogs(context.Context, ethereum.FilterQuery, chan<- types.Log) (ethereum.Subscription, error) {
	return nil, errors.New("decoder: SubscribeFilterLogs is not supported")
}

func NewDecoder(cb caller.ChainBackend, abis *ABIContainer) (*Decoder, error) {
	createMarketTopic := abis.MorphoABI.Events[string(CreateMarket)].ID
	topics := map[EventName]common.Hash{}
	topics[CreateMarket] = createMarketTopic

	filterer, err := morphoabi.NewMorphoFilterer(common.HexToAddress(MorphoAddress), filtererAdapter{cb})
	if err != nil {
		return nil, err
	}

	return &Decoder{
		cb:       cb,
		topics:   topics,
		abis:     abis,
		filterer: filterer,
	}, nil
}

func (d *Decoder) DecodeMorphoCreateMarket(logs []types.Log) ([]*morphoabi.MorphoCreateMarket, error) {
	res := []*morphoabi.MorphoCreateMarket{}
	for _, l := range logs {
		parsed, err := d.filterer.ParseCreateMarket(l)
		if err != nil {
			return nil, fmt.Errorf("parser: parse create market: %w", err)
		}

		res = append(res, parsed)
	}

	return res, nil
}

func (d *Decoder) DecodeBorrowRateView(results []multicallabi.Multicall3Return) ([]*big.Int, error) {
	decoded := make([]*big.Int, len(results))
	for i, res := range results {
		if !res.Success {
			return nil, fmt.Errorf("borrowRateView call reverted")
		}

		var rate *big.Int
		if err := d.abis.IrmABI.UnpackIntoInterface(&rate, "borrowRateView", res.ReturnData); err != nil {
			return nil, fmt.Errorf("unpack borrow rate at index %d: %w", i, err)
		}
		decoded[i] = rate
	}

	return decoded, nil
}

func (d *Decoder) DecodeMarkets(results []multicallabi.Multicall3Return) ([]Market, error) {
	decoded := make([]Market, len(results))
	for i, res := range results {
		if !res.Success {
			return nil, fmt.Errorf("market call reverted")
		}

		var market Market
		if err := d.abis.MorphoABI.UnpackIntoInterface(&market, "market", res.ReturnData); err != nil {
			return nil, fmt.Errorf("unpack market at index %d: %w", i, err)
		}
		decoded[i] = market
	}

	return decoded, nil
}

func (d *Decoder) MustTopic(name EventName) common.Hash {
	topic, ok := d.topics[name]
	if !ok {
		panic(fmt.Sprintf("topic %s not found in decoder topics; please, check contract"))
	}

	return topic
}
