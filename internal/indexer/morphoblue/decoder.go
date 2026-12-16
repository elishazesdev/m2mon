package indexer

import (
	"context"
	"errors"
	"fmt"

	"github.com/elishazesdev/mv2mon/internal/indexer/morphoblue/abi"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type ChainBackend interface {
	bind.ContractTransactor
	bind.ContractCaller

	FilterLogs(ctx context.Context, q ethereum.FilterQuery) ([]types.Log, error)
}

type transactorAdapter struct{ ChainBackend }

type filtererAdapter struct{ ChainBackend }

func (filtererAdapter) SubscribeFilterLogs(context.Context, ethereum.FilterQuery, chan<- types.Log) (ethereum.Subscription, error) {
	return nil, errors.New("decoder: SubscribeFilterLogs is not supported")
}

type EventName string

const (
	CreateMarket EventName = "CreateMarket"
)

type Parser struct {
	cb     ChainBackend
	topics map[EventName]common.Hash

	filterer *abi.MorphoFilterer
}

func NewParser(cb ChainBackend) (*Parser, error) {
	parsedAbi, err := abi.MorphoMetaData.GetAbi()
	if err != nil {
		return nil, err
	}

	createMarketTopic := parsedAbi.Events[string(CreateMarket)].ID
	topics := map[EventName]common.Hash{}
	topics[CreateMarket] = createMarketTopic

	filterer, err := abi.NewMorphoFilterer(common.HexToAddress(MorphoAddress), filtererAdapter{cb})
	if err != nil {
		return nil, err
	}

	return &Parser{
		cb:       cb,
		topics:   topics,
		filterer: filterer,
	}, nil
}

func (d *Parser) ParseLogs(ctx context.Context, logs []types.Log) ([]*abi.MorphoCreateMarket, error) {
	res := []*abi.MorphoCreateMarket{}
	for _, l := range logs {
		parsed, err := d.filterer.ParseCreateMarket(l)
		if err != nil {
			return nil, fmt.Errorf("parser: parse create market: %w", err)
		}

		res = append(res, parsed)
	}

	return res, nil
}

func (d *Parser) MustTopic(name EventName) common.Hash {
	topic, ok := d.topics[name]
	if !ok {
		panic(fmt.Sprintf("topic %s not found in decoder topics; please, check contract"))
	}

	return topic
}
