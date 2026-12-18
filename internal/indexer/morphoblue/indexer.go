package morphoblue

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"strings"
	"time"

	"github.com/elishazesdev/mv2mon/internal/database"
	"github.com/elishazesdev/mv2mon/internal/indexer/abi/morphoabi"
	"github.com/elishazesdev/mv2mon/internal/indexer/caller"
	"github.com/elishazesdev/mv2mon/internal/models"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
)

const MorphoAddress = "0xBBBBBbbBBb9cC5e90e3b3Af64bdAF62C37EEFFCb"

const MorphoBlockDeploy = 18883124

const (
	DefaultChunkSize = 20000
	MinChunkSize     = 2000

	// progressEveryBlocks is the interval of the backfill progress INFO log.
	progressEveryBlocks = 1000
)

type Store interface {
	Cursor(ctx context.Context, chainID int32) (*models.Cursor, error)
	InitCursor(ctx context.Context, chainID int32, block int64, hash []byte) error
}

var ErrInterrupted = errors.New("indexer: interrupted by shutdown")

func Run(
	ctx context.Context,
	chainId int32,
	store Store,
	backend caller.ChainBackend,
	decoder *Decoder,
) (map[MarketId]*morphoabi.MorphoCreateMarket, error) {
	indexer := &indexer{
		logs:          backend,
		store:         store,
		header:        backend,
		block:         backend,
		decoder:       decoder,
		chainId:       chainId,
		confirmations: 12,
		endBlock:      18983124,
	}

	return indexer.run(ctx)
}

type indexer struct {
	logs    caller.LogFetcher
	header  caller.HeadFetcher
	block   caller.BlockFetcher
	store   Store
	decoder *Decoder

	// configurations
	chainId       int32
	confirmations uint64 // default 12
	endBlock      uint64
}

func (i *indexer) run(ctx context.Context) (map[MarketId]*morphoabi.MorphoCreateMarket, error) {
	started := time.Now()
	markets := map[MarketId]*morphoabi.MorphoCreateMarket{}

	cur, err := i.store.Cursor(ctx, i.chainId)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ErrInterrupted
		}
		if errors.Is(err, database.ErrCursorNotFound) {
			if err := ctx.Err(); err != nil {
				return nil, ErrInterrupted
			}
			cur, err = i.initCursor(ctx)
			if err != nil {
				return nil, err
			}
		} else {
			return nil, fmt.Errorf("read cursor: %w", err)
		}
	}

	lastLogged := uint64(cur.LastBlock)
	for {
		if err := ctx.Err(); err != nil {
			slog.WarnContext(ctx, "indexer interrupted", "cursor", cur.LastBlock, "reason", err)
			return nil, ErrInterrupted
		}

		// TODO: reorg

		head, err := i.block.BlockNumber(ctx)
		if err != nil {
			if err := ctx.Err(); err != nil {
				slog.WarnContext(ctx, "indexer interrupted", "cursor", cur.LastBlock, "reason", err)
			}
			return nil, fmt.Errorf("current block: %w", err)
		}
		var safe uint64
		if head > i.confirmations {
			safe = head - i.confirmations
		}
		target := safe
		if i.endBlock != 0 && i.endBlock < target {
			target = i.endBlock
		}
		if uint64(cur.LastBlock) >= target {
			slog.InfoContext(ctx, "backfill up to date",
				"cursor", cur.LastBlock, "target", target,
				"elapsed", time.Since(started).Round(time.Millisecond))
			return markets, nil
		}

		wantEnd := uint64(cur.LastBlock) + DefaultChunkSize
		if wantEnd > target {
			wantEnd = target
		}
		market, err := i.processChunk(ctx, cur, wantEnd, &lastLogged, started)
		if err != nil {
			if ctx.Err() != nil {
				slog.WarnContext(ctx, "indexer interrupted", "cursor", cur.LastBlock, "reason", err)
			}
			return nil, err
		}
		for _, m := range market {
			markets[m.Id] = m
		}
	}
}

func (i *indexer) initCursor(ctx context.Context) (*models.Cursor, error) {
	hdr, err := i.header.HeaderByNumber(ctx, new(big.Int).SetUint64(MorphoBlockDeploy))
	if err != nil {
		return nil, fmt.Errorf("header of deploy block %d: %w", MorphoBlockDeploy, err)
	}

	hash := hdr.Hash().Bytes()
	if err := i.store.InitCursor(ctx, i.chainId, MorphoBlockDeploy, hash); err != nil {
		return nil, fmt.Errorf("init cursor at deploy block %d: %w", MorphoBlockDeploy, err)
	}

	return &models.Cursor{
		ChainID:   i.chainId,
		LastBlock: MorphoBlockDeploy,
		Hash:      hash,
	}, nil
}

func (i *indexer) processChunk(
	ctx context.Context,
	cur *models.Cursor,
	wantEnd uint64,
	lastLogged *uint64,
	started time.Time,
) ([]*morphoabi.MorphoCreateMarket, error) {
	from := uint64(cur.LastBlock) + 1
	if from > wantEnd {
		return nil, nil
	}

	markets, end, err := i.fetchChunk(ctx, from, wantEnd)
	if err != nil {
		return nil, err
	}

	hdr, err := i.header.HeaderByNumber(ctx, new(big.Int).SetUint64(end))
	if err != nil {
		return nil, fmt.Errorf("header of chunk end %d: %w", end, err)
	}
	next := models.Cursor{ChainID: i.chainId, LastBlock: int64(end), Hash: hdr.Hash().Bytes()}

	*cur = next
	if uint64(cur.LastBlock)-*lastLogged >= progressEveryBlocks {
		slog.InfoContext(ctx, "indexer",
			"from", from, "to", cur.LastBlock,
			"elapsed", time.Since(started).Round(time.Millisecond))
		*lastLogged = uint64(cur.LastBlock)
	} else {
		slog.DebugContext(ctx, "indexer chunk committed", "from", from, "to", cur.LastBlock)
	}

	return markets, nil
}

func (i *indexer) fetchChunk(ctx context.Context, from, wantEnd uint64) ([]*morphoabi.MorphoCreateMarket, uint64, error) {
	size := wantEnd - from + 1
	for {
		end := from + size - 1
		q := ethereum.FilterQuery{
			FromBlock: new(big.Int).SetUint64(from),
			ToBlock:   new(big.Int).SetUint64(end),
			Addresses: []common.Address{common.HexToAddress(MorphoAddress)},
			Topics:    [][]common.Hash{{i.decoder.MustTopic(CreateMarket)}},
		}
		logs, err := i.logs.FilterLogs(ctx, q)
		if err != nil {
			if ctx.Err() != nil {
				return nil, 0, ctx.Err()
			}
			if isBlockRangeError(err) && size/2 >= MinChunkSize {
				slog.WarnContext(ctx, "provider rejected block range, splitting chunk",
					"from", from, "size", size, "error", err)
				size /= 2
				continue
			}
			return nil, 0, fmt.Errorf("eth_getLogs %d..%d: %w", from, end, err)
		}
		res, err := i.decoder.DecodeMorphoCreateMarket(logs)
		if err != nil {
			return nil, 0, fmt.Errorf("decode chunk %d..%d: %w", from, end, err)
		}

		return res, end, nil
	}
}

func isBlockRangeError(err error) bool {
	m := strings.ToLower(err.Error())
	for _, s := range []string{"block range", "too many blocks", "range too large", "exceeds max block"} {
		if strings.Contains(m, s) {
			return true
		}
	}
	return false
}
