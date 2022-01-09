package mempool

import (
	"context"
	"encoding/hex"
	"fmt"
	"log"
	"math/big"
	"strings"
	"sync"
	"time"

	"github.com/mictorres-alpha/execution-engine/internal/rpc"
	"github.com/mictorres-alpha/execution-engine/internal/types"
)

// Known DEX router method selectors
var knownSelectors = map[string]string{
	"7ff36ab5": "swapExactETHForTokens",
	"38ed1739": "swapExactTokensForTokens",
	"18cbafe5": "swapExactTokensForETH",
	"fb3bdb41": "swapETHForExactTokens",
	"5c11d795": "swapExactTokensForTokensSupportingFeeOnTransferTokens",
	"b6f9de95": "swapExactETHForTokensSupportingFeeOnTransferTokens",
	"791ac947": "swapExactTokensForETHSupportingFeeOnTransferTokens",
	"04e45aaf": "exactInputSingle",
	"b858183f": "exactInput",
	"5023b4df": "exactOutputSingle",
	"09b81346": "exactOutput",
	"3593564c": "execute",
}

type PendingTx struct {
	Hash       string
	From       string
	To         string
	Value      *big.Int
	GasPrice   *big.Int
	GasLimit   uint64
	Data       string
	Method     string
	Timestamp  time.Time
	Chain      types.ChainID
}

func (p *PendingTx) IsSwap() bool {
	return p.Method != "" && p.Method != "unknown"
}

func (p *PendingTx) GasPriceGwei() float64 {
	if p.GasPrice == nil {
		return 0
	}
	f := new(big.Float).Quo(new(big.Float).SetInt(p.GasPrice), new(big.Float).SetFloat64(1e9))
	gwei, _ := f.Float64()
	return gwei
}

type Watcher struct {
	client     *rpc.Client
	chain      types.ChainID
	pending    map[string]*PendingTx
	mu         sync.RWMutex
	callbacks  []func(*PendingTx)
	maxPending int
}

func NewWatcher(client *rpc.Client, chain types.ChainID) *Watcher {
	return &Watcher{
		client:     client,
		chain:      chain,
		pending:    make(map[string]*PendingTx),
		maxPending: 10000,
	}
}

func (w *Watcher) OnSwapDetected(callback func(*PendingTx)) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.callbacks = append(w.callbacks, callback)
}

func (w *Watcher) Watch(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	log.Printf("[mempool] watching %s (interval: %v)", w.chain, interval)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.poll(ctx)
		}
	}
}

func (w *Watcher) poll(ctx context.Context) {
	// In production, this would use eth_subscribe for newPendingTransactions
	// For now, we just track gas price changes as a proxy
	block, err := w.client.BlockNumber(ctx)
	if err != nil {
		log.Printf("[mempool] block number error: %v", err)
		return
	}
	_ = block
}

func (w *Watcher) ProcessTx(txData map[string]interface{}) *PendingTx {
	tx := &PendingTx{
		Timestamp: time.Now(),
		Chain:     w.chain,
	}

	if hash, ok := txData["hash"].(string); ok {
		tx.Hash = hash
	}
	if from, ok := txData["from"].(string); ok {
		tx.From = from
	}
	if to, ok := txData["to"].(string); ok {
		tx.To = to
	}

	if valueHex, ok := txData["value"].(string); ok {
		tx.Value = hexToBigInt(valueHex)
	}
	if gasPriceHex, ok := txData["gasPrice"].(string); ok {
		tx.GasPrice = hexToBigInt(gasPriceHex)
	}
	if gasHex, ok := txData["gas"].(string); ok {
		gas := hexToBigInt(gasHex)
		if gas != nil {
			tx.GasLimit = gas.Uint64()
		}
	}

	if data, ok := txData["input"].(string); ok {
		tx.Data = data
		tx.Method = decodeMethodSelector(data)
	}

	w.mu.Lock()
	if len(w.pending) >= w.maxPending {
		w.evictOldest()
	}
	w.pending[tx.Hash] = tx
	w.mu.Unlock()

	if tx.IsSwap() {
		w.mu.RLock()
		callbacks := make([]func(*PendingTx), len(w.callbacks))
		copy(callbacks, w.callbacks)
		w.mu.RUnlock()

		for _, cb := range callbacks {
			cb(tx)
		}
	}

	return tx
}

func (w *Watcher) evictOldest() {
	var oldest string
	var oldestTime time.Time
	first := true

	for hash, tx := range w.pending {
		if first || tx.Timestamp.Before(oldestTime) {
			oldest = hash
			oldestTime = tx.Timestamp
			first = false
		}
	}

	if oldest != "" {
		delete(w.pending, oldest)
	}
}

func (w *Watcher) PendingSwaps() []*PendingTx {
	w.mu.RLock()
	defer w.mu.RUnlock()

	var swaps []*PendingTx
	for _, tx := range w.pending {
		if tx.IsSwap() {
			swaps = append(swaps, tx)
		}
	}
	return swaps
}

func (w *Watcher) PendingCount() int {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return len(w.pending)
}

func decodeMethodSelector(input string) string {
	clean := strings.TrimPrefix(input, "0x")
	if len(clean) < 8 {
		return "unknown"
	}
	selector := clean[:8]
	if name, ok := knownSelectors[selector]; ok {
		return name
	}
	return "unknown"
}

func hexToBigInt(hexStr string) *big.Int {
	clean := strings.TrimPrefix(hexStr, "0x")
	if clean == "" {
		return big.NewInt(0)
	}
	_, err := hex.DecodeString(clean)
	if err != nil {
		return big.NewInt(0)
	}
	n := new(big.Int)
	n.SetString(clean, 16)
	return n
}
