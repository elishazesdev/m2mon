package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/elishazesdev/mv2mon/internal/database"
	"github.com/elishazesdev/mv2mon/internal/indexer/abi/morphoabi"
	"github.com/elishazesdev/mv2mon/internal/indexer/abi/morphoabi/irmabi"
	multicallabi "github.com/elishazesdev/mv2mon/internal/indexer/abi/multicall"
	"github.com/elishazesdev/mv2mon/internal/indexer/caller"
	"github.com/elishazesdev/mv2mon/internal/indexer/morphoblue"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	dialCtx, cancelDial := context.WithTimeout(ctx, 5*time.Second)
	defer cancelDial()
	backend, err := ethclient.DialContext(dialCtx, os.Getenv("RPC_URL"))
	if err != nil {
		panic(err)
	}
	defer backend.Close()

	mc, err := caller.NewMulticall3(backend, common.HexToAddress(caller.MulticallAddress))
	if err != nil {
		panic(err)
	}

	runCtx, cancelRun := context.WithCancel(ctx)
	defer cancelRun()

	abis, err := initABIs()
	if err != nil {
		panic(err)
	}

	decoder, err := morphoblue.NewDecoder(backend, abis)
	if err != nil {
		panic(err)
	}

	marketReader, err := morphoblue.NewReader(backend, common.HexToAddress(morphoblue.MorphoAddress), mc, decoder)
	if err != nil {
		panic(err)
	}

	runResults, err := morphoblue.Run(runCtx, 1, database.NewInMem(), backend, decoder)
	if err != nil {
		panic(err)
	}

	exCtx, exDial := context.WithTimeout(ctx, 20*time.Second)
	defer exDial()

	ids := make([]morphoblue.MarketId, 0, len(runResults))
	paramsCache := make(map[morphoblue.MarketId]morphoblue.MarketParams)
	for id, m := range runResults {
		paramsCache[id] = morphoblue.MarketParams{
			LoanToken:       m.MarketParams.LoanToken,
			CollateralToken: m.MarketParams.CollateralToken,
			Oracle:          m.MarketParams.Oracle,
			Irm:             m.MarketParams.Irm,
			LLTV:            m.MarketParams.Lltv,
		}
		ids = append(ids, id)
	}
	marketData, err := marketReader.MarketsWithRate(exCtx, ids, paramsCache, nil)
	if err != nil {
		panic(err)
	}

	for _, d := range marketData {
		fmt.Printf("\n\nmarket data: %+v\n", d)
	}
}

func emptyAddr() common.Address {
	return common.Address{}
}

func emptyHash() common.Hash {
	return common.Hash{}
}

func initABIs() (*morphoblue.ABIContainer, error) {
	morphoAbi, err := morphoabi.MorphoMetaData.GetAbi()
	if err != nil {
		return nil, err
	}

	irmAbi, err := irmabi.IrmMetaData.GetAbi()
	if err != nil {
		return nil, err
	}

	multicall3ABI, err := multicallabi.MulticallMetaData.GetAbi()
	if err != nil {
		return nil, err
	}

	return &morphoblue.ABIContainer{
		MorphoABI:     morphoAbi,
		IrmABI:        irmAbi,
		Multicall3ABI: multicall3ABI,
	}, nil
}
