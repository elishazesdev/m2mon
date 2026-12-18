package morphoblue

import (
	"context"
	"fmt"
	"log/slog"
	"math/big"

	"github.com/elishazesdev/mv2mon/internal/indexer/abi/morphoabi"
	"github.com/elishazesdev/mv2mon/internal/indexer/abi/morphoabi/irmabi"
	multicallabi "github.com/elishazesdev/mv2mon/internal/indexer/abi/multicall"
	"github.com/elishazesdev/mv2mon/internal/indexer/caller"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
)

const MaxMorphoBlueFee = 0.25e18 // 25%

type MarketId [32]byte

// MarketParams (IMorpho.sol:6-11)
//
//	struct MarketParams {
//	    address loanToken;
//	    address collateralToken;
//	    address oracle;
//	    address irm;
//	    uint256 lltv;
//	}
type MarketParams struct {
	LoanToken       common.Address // ex: USDC
	CollateralToken common.Address // ex: WETH
	Oracle          common.Address
	Irm             common.Address // interest rate model
	LLTV            *big.Int       // liquidation threshold
}

func NewMarketParams(
	loanToken common.Address,
	collaterlToken common.Address,
	oracle common.Address,
	irm common.Address,
	lltv *big.Int,
) MarketParams {
	return MarketParams{
		LoanToken:       loanToken,
		CollateralToken: collaterlToken,
		Oracle:          oracle,
		Irm:             irm,
		LLTV:            lltv,
	}
}

// Market (IMorpho.sol:26-33)
//
//	struct Market {
//	    uint128 totalSupplyAssets;
//	    uint128 totalSupplyShares;
//	    uint128 totalBorrowAssets;
//	    uint128 totalBorrowShares;
//	    uint128 lastUpdate;
//	    uint128 fee;
//	}
type Market struct {
	Id MarketId // unuqie identifuer, not part of real struct.

	TotalSupplyAssets *big.Int
	TotalSupplyShares *big.Int
	TotalBorrowAssets *big.Int
	TotalBorrowShares *big.Int
	LastUpdate        *big.Int
	Fee               *big.Int
}

type MarketData struct {
	Id         MarketId
	Params     MarketParams
	Market     Market
	BorrowRate *big.Int // empty if irm empty

	BlockTimestamp uint64
	Elapsed        *big.Int // blockTimestamp - LastUpdate (seconds)
}

type Reader struct {
	caller   *morphoabi.MorphoCaller
	mc       *caller.Multicall3
	contract common.Address
	decoder  *Decoder
}

func NewReader(
	caller bind.ContractCaller,
	contract common.Address,
	mc *caller.Multicall3,
	decoder *Decoder,
) (*Reader, error) {
	c, err := morphoabi.NewMorphoCaller(contract, caller)
	if err != nil {
		return nil, err
	}

	return &Reader{
		caller:   c,
		mc:       mc,
		contract: contract,
		decoder:  decoder,
	}, nil
}

type CallOpts struct {
	Pending     bool
	From        common.Address
	BlockNumber *big.Int
	BlockHash   common.Hash
}

func (mr *Reader) Markets(ctx context.Context, ids []MarketId) ([]Market, error) {
	calls := make([]multicallabi.Multicall3Call3, 0, len(ids))
	for _, id := range ids {
		marketCallData, err := mr.decoder.abis.MorphoABI.Pack("market", id)
		if err != nil {
			return nil, err
		}
		call := multicallabi.Multicall3Call3{
			Target:       common.HexToAddress(MorphoAddress),
			AllowFailure: false,
			CallData:     marketCallData,
		}
		calls = append(calls, call)
	}

	results, err := mr.mc.Aggregate3(ctx, calls, nil)
	if err != nil {
		return nil, err
	}

	return mr.decoder.DecodeMarkets(results)
}

func (mr *Reader) Market(ctx context.Context, id MarketId, opts CallOpts) (*Market, error) {
	callOpts := &bind.CallOpts{
		Pending:     opts.Pending,
		From:        opts.From,
		BlockNumber: opts.BlockNumber,
		BlockHash:   opts.BlockHash,
		Context:     ctx,
	}
	res, err := mr.caller.Market(callOpts, id)
	if err != nil {
		return nil, err
	}

	return &Market{
		Id:                id,
		TotalSupplyAssets: res.TotalSupplyAssets,
		TotalSupplyShares: res.TotalBorrowShares,
		TotalBorrowAssets: res.TotalBorrowAssets,
		TotalBorrowShares: res.TotalBorrowShares,
		LastUpdate:        res.LastUpdate,
		Fee:               res.Fee,
	}, nil
}

type BorrowRateViewRequest struct {
	MarketParams MarketParams
	Market       Market
}

func (mr *Reader) BorrowRateView(ctx context.Context, reqs []BorrowRateViewRequest) ([]*big.Int, error) {
	calls := make([]multicallabi.Multicall3Call3, 0, len(reqs))
	for _, req := range reqs {
		if req.MarketParams.Irm == (common.Address{}) {
			slog.WarnContext(ctx, "empty irm... skiped")
			continue
		}

		marketParams := irmabi.MarketParams{
			LoanToken:       req.MarketParams.LoanToken,
			CollateralToken: req.MarketParams.CollateralToken,
			Oracle:          req.MarketParams.Oracle,
			Irm:             req.MarketParams.Irm,
			Lltv:            req.MarketParams.LLTV,
		}
		market := irmabi.Market{
			TotalSupplyAssets: req.Market.TotalSupplyAssets,
			TotalSupplyShares: req.Market.TotalSupplyShares,
			TotalBorrowAssets: req.Market.TotalBorrowAssets,
			TotalBorrowShares: req.Market.TotalBorrowShares,
			LastUpdate:        req.Market.LastUpdate,
			Fee:               req.Market.Fee,
		}
		callData, err := mr.decoder.abis.IrmABI.Pack("borrowRateView", marketParams, market)
		if err != nil {
			return nil, err
		}
		call := multicallabi.Multicall3Call3{
			Target:       req.MarketParams.Irm,
			AllowFailure: false,
			CallData:     callData,
		}
		calls = append(calls, call)
	}

	results, err := mr.mc.Aggregate3(ctx, calls, nil)
	if err != nil {
		return nil, err
	}

	return mr.decoder.DecodeBorrowRateView(results)
}

func (mr *Reader) MarketsWithRate(
	ctx context.Context,
	ids []MarketId,
	paramsCache map[MarketId]MarketParams,
	blockNumber *big.Int,
) (map[MarketId]MarketData, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	var (
		marketCalls = make([]multicallabi.Multicall3Call3, 0, len(ids))
		validUrls   = make([]MarketId, 0, len(ids))
	)

	tsCallData, err := mr.decoder.abis.Multicall3ABI.Pack("getCurrentBlockTimestamp")
	if err != nil {
		return nil, fmt.Errorf("pack getCurrentBlockTimestamp: %w", err)
	}
	marketCalls = append(marketCalls, multicallabi.Multicall3Call3{
		Target:       common.HexToAddress(caller.MulticallAddress),
		AllowFailure: false,
		CallData:     tsCallData,
	})

	for _, id := range ids {
		if _, ok := paramsCache[id]; !ok {
			slog.WarnContext(ctx, "market params not found in cache, skipping", "id", id)
			continue
		}

		callData, err := mr.decoder.abis.MorphoABI.Pack("market", id)
		if err != nil {
			return nil, fmt.Errorf("pack market (%x): %w", id, err)
		}

		marketCalls = append(marketCalls, multicallabi.Multicall3Call3{
			Target:       common.HexToAddress(MorphoAddress),
			AllowFailure: false,
			CallData:     callData,
		})
		validUrls = append(validUrls, id)
	}

	if len(marketCalls) == 0 {
		return nil, nil
	}

	marketResults, err := mr.mc.Aggregate3(ctx, marketCalls, blockNumber)
	if err != nil {
		return nil, fmt.Errorf("aggregate3 markets: %w", err)
	}

	if !marketResults[0].Success {
		return nil, fmt.Errorf("getCurrentBlockTimestamp reverted")
	}
	var blockTsBig *big.Int
	if err := mr.decoder.abis.Multicall3ABI.UnpackIntoInterface(&blockTsBig, "getCurrentBlockTimestamp", marketResults[0].ReturnData); err != nil {
		return nil, fmt.Errorf("unpack getCurrentBlockTimestamp: %w", err)
	}

	markets, err := mr.decoder.DecodeMarkets(marketResults[1:])
	if err != nil {
		return nil, err
	}

	out := make(map[MarketId]MarketData, len(validUrls))
	for i, id := range validUrls {
		m := markets[i]
		elapsed := new(big.Int).Sub(blockTsBig, m.LastUpdate)
		if elapsed.Sign() < 0 {
			elapsed = big.NewInt(0)
		}
		out[id] = MarketData{
			Id:             id,
			Params:         paramsCache[id],
			Market:         markets[i],
			BlockTimestamp: blockTsBig.Uint64(),
			Elapsed:        elapsed,
		}
	}

	var (
		rateCalls = make([]multicallabi.Multicall3Call3, 0, len(validUrls))
		rateIds   = make([]MarketId, 0, len(validUrls))
	)

	for _, id := range validUrls {
		data := out[id]
		if data.Params.Irm == (common.Address{}) {
			data.BorrowRate = big.NewInt(0)
			out[id] = data
			continue
		}

		irmParams := irmabi.MarketParams{
			LoanToken:       data.Params.LoanToken,
			CollateralToken: data.Params.CollateralToken,
			Oracle:          data.Params.Oracle,
			Irm:             data.Params.Irm,
			Lltv:            data.Params.LLTV,
		}
		irmMarket := irmabi.Market{
			TotalSupplyAssets: data.Market.TotalSupplyAssets,
			TotalSupplyShares: data.Market.TotalBorrowShares,
			TotalBorrowAssets: data.Market.TotalBorrowAssets,
			TotalBorrowShares: data.Market.TotalBorrowShares,
			LastUpdate:        data.Market.LastUpdate,
			Fee:               data.Market.Fee,
		}

		callData, err := mr.decoder.abis.IrmABI.Pack("borrowRateView", irmParams, irmMarket)
		if err != nil {
			return nil, fmt.Errorf("pack borrowRateView(%x): %w", id, err)
		}

		rateCalls = append(rateCalls, multicallabi.Multicall3Call3{
			Target:       data.Params.Irm,
			AllowFailure: false,
			CallData:     callData,
		})
		rateIds = append(rateIds, id)
	}

	if len(rateCalls) > 0 {
		rateResults, err := mr.mc.Aggregate3(ctx, rateCalls, blockNumber)
		if err != nil {
			return nil, fmt.Errorf("aggregate3 borrowRateView: %w", err)
		}

		rates, err := mr.decoder.DecodeBorrowRateView(rateResults)
		if err != nil {
			return nil, err
		}

		for i, id := range rateIds {
			data := out[id]
			data.BorrowRate = rates[i]
			out[id] = data
		}
	}

	return out, nil
}
