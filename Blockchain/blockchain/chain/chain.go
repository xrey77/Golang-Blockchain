package chain

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	bolt "go.etcd.io/bbolt"
)

var (
	blocksBucket = []byte("blocks")
	metaBucket   = []byte("meta")
	lastHashKey  = []byte("last_hash")
)

type Block struct {
	Index     int             `json:"index"`
	Timestamp int64           `json:"timestamp"`
	Data      json.RawMessage `json:"data"`
	PrevHash  string          `json:"prev_hash"`
	Hash      string          `json:"hash"`
}

func (b Block) ComputeHash() string {
	record := fmt.Sprintf("%d|%d|%s|%s", b.Index, b.Timestamp, string(b.Data), b.PrevHash)
	sum := sha256.Sum256([]byte(record))
	return hex.EncodeToString(sum[:])
}

type Blockchain struct {
	mu       sync.Mutex
	db       *bolt.DB
	lastHash string
	lastIdx  int
}

func OpenBlockchain(dbPath string) (*Blockchain, error) {
	db, err := bolt.Open(dbPath, 0600, &bolt.Options{Timeout: 2 * time.Second})
	if err != nil {
		return nil, err
	}

	bc := &Blockchain{db: db}

	err = db.Update(func(tx *bolt.Tx) error {
		bkt, err := tx.CreateBucketIfNotExists(blocksBucket)
		if err != nil {
			return err
		}
		meta, err := tx.CreateBucketIfNotExists(metaBucket)
		if err != nil {
			return err
		}

		tip := meta.Get(lastHashKey)
		if len(tip) == 0 {
			genesis := Block{
				Index:     0,
				Timestamp: time.Now().UTC().Unix(),
				Data:      json.RawMessage(`{"genesis":true}`),
				PrevHash:  "",
			}
			genesis.Hash = genesis.ComputeHash()

			raw, err := json.Marshal(genesis)
			if err != nil {
				return err
			}
			if err := bkt.Put([]byte(genesis.Hash), raw); err != nil {
				return err
			}
			if err := meta.Put(lastHashKey, []byte(genesis.Hash)); err != nil {
				return err
			}
			bc.lastHash = genesis.Hash
			bc.lastIdx = genesis.Index
			return nil
		}

		var latest Block
		if err := json.Unmarshal(bkt.Get(tip), &latest); err != nil {
			return err
		}
		bc.lastHash = latest.Hash
		bc.lastIdx = latest.Index
		return nil
	})
	if err != nil {
		_ = db.Close()
		return nil, err
	}

	return bc, nil
}

func (bc *Blockchain) Close() error {
	return bc.db.Close()
}

func (bc *Blockchain) AddJSON(v any) (Block, error) {
	payload, err := json.Marshal(v)
	if err != nil {
		return Block{}, err
	}

	bc.mu.Lock()
	defer bc.mu.Unlock()

	next := Block{
		Index:     bc.lastIdx + 1,
		Timestamp: time.Now().UTC().Unix(),
		Data:      payload,
		PrevHash:  bc.lastHash,
	}
	next.Hash = next.ComputeHash()

	raw, err := json.Marshal(next)
	if err != nil {
		return Block{}, err
	}

	err = bc.db.Update(func(tx *bolt.Tx) error {
		if err := tx.Bucket(blocksBucket).Put([]byte(next.Hash), raw); err != nil {
			return err
		}
		return tx.Bucket(metaBucket).Put(lastHashKey, []byte(next.Hash))
	})
	if err != nil {
		return Block{}, err
	}

	bc.lastHash = next.Hash
	bc.lastIdx = next.Index
	return next, nil
}

func (bc *Blockchain) GetByHash(hash string) (Block, bool, error) {
	var blk Block
	var found bool

	err := bc.db.View(func(tx *bolt.Tx) error {
		raw := tx.Bucket(blocksBucket).Get([]byte(hash))
		if raw == nil {
			return nil
		}
		found = true
		return json.Unmarshal(raw, &blk)
	})
	return blk, found, err
}

// package chain

// import (
// 	"crypto/sha256"
// 	"encoding/hex"
// 	"encoding/json"
// 	"fmt"
// 	"sync"
// 	"time"
// )

// type Block struct {
// 	Index     int    `json:"index"`
// 	Timestamp int64  `json:"timestamp"`
// 	DataHash  string `json:"data_hash"`
// 	PrevHash  string `json:"prev_hash"`
// 	Hash      string `json:"hash"`
// }

// func HashDTO(v any) (string, error) {
// 	payload, err := json.Marshal(v)
// 	if err != nil {
// 		return "", err
// 	}
// 	sum := sha256.Sum256(payload)
// 	return hex.EncodeToString(sum[:]), nil
// }

// func (b Block) ComputeHash() string {
// 	record := fmt.Sprintf("%d|%d|%s|%s", b.Index, b.Timestamp, b.DataHash, b.PrevHash)
// 	sum := sha256.Sum256([]byte(record))
// 	return hex.EncodeToString(sum[:])
// }

// type Blockchain struct {
// 	mu     sync.Mutex
// 	Blocks []Block
// }

// func NewBlockchain() *Blockchain {
// 	genesisHash, _ := HashDTO(map[string]bool{"genesis": true})
// 	genesis := Block{
// 		Index:     0,
// 		Timestamp: time.Now().UTC().Unix(),
// 		DataHash:  genesisHash,
// 		PrevHash:  "",
// 	}
// 	genesis.Hash = genesis.ComputeHash()
// 	return &Blockchain{Blocks: []Block{genesis}}
// }

// func (bc *Blockchain) AddJSON(v any) (Block, error) {
// 	dataHash, err := HashDTO(v)
// 	if err != nil {
// 		return Block{}, err
// 	}

// 	bc.mu.Lock()
// 	defer bc.mu.Unlock()

// 	prev := bc.Blocks[len(bc.Blocks)-1]
// 	next := Block{
// 		Index:     prev.Index + 1,
// 		Timestamp: time.Now().UTC().Unix(),
// 		DataHash:  dataHash,
// 		PrevHash:  prev.Hash,
// 	}
// 	next.Hash = next.ComputeHash()
// 	bc.Blocks = append(bc.Blocks, next)
// 	return next, nil
// }
