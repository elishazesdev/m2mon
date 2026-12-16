package database

import (
	"context"
	"errors"
	"sync"

	"github.com/elishazesdev/mv2mon/internal/models"
)

var ErrCursorNotFound = errors.New("cursor not found")

type InMem struct {
	mu      sync.Mutex
	cursors map[int32]*models.Cursor
}

func NewInMem() *InMem {
	return &InMem{
		cursors: make(map[int32]*models.Cursor),
	}
}

func (im *InMem) Cursor(ctx context.Context, chainID int32) (*models.Cursor, error) {
	im.mu.Lock()
	defer im.mu.Unlock()

	cur, ok := im.cursors[chainID]
	if !ok {
		return nil, ErrCursorNotFound
	}
	return cur, nil
}

func (im *InMem) InitCursor(ctx context.Context, chainID int32, block int64, hash []byte) error {
	im.mu.Lock()
	defer im.mu.Unlock()

	cur := &models.Cursor{
		ChainID:   chainID,
		LastBlock: block,
		Hash:      hash,
	}
	im.cursors[chainID] = cur
	return nil
}
