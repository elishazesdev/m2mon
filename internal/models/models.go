package models

// Cursor is the persisted sync position of the indexer: chain, last ingested
// block and its hash.
type Cursor struct {
	ChainID   int32
	LastBlock int64
	Hash      []byte // 32 bytes
}
