package mempool

import (
	"math/big"
	"testing"

	"github.com/mictorres-alpha/execution-engine/internal/types"
)

func TestDecodeMethodSelector(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"0x38ed1739abcdef...", "swapExactTokensForTokens"},
		{"0x7ff36ab5abcdef...", "swapExactETHForTokens"},
		{"0x04e45aafabcdef...", "exactInputSingle"},
		{"0x3593564cabcdef...", "execute"},
		{"0xdeadbeefabcdef...", "unknown"},
		{"0x12", "unknown"},
		{"", "unknown"},
	}

	for _, tt := range tests {
		got := decodeMethodSelector(tt.input)
		if got != tt.expected {
			t.Errorf("decodeMethodSelector(%q) = %q, want %q", tt.input, got, tt.expected)
		}
	}
}

func TestHexToBigInt(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
	}{
		{"0x0", 0},
		{"0x1", 1},
		{"0xff", 255},
		{"0x100", 256},
		{"", 0},
	}

	for _, tt := range tests {
		got := hexToBigInt(tt.input)
		if got.Int64() != tt.expected {
			t.Errorf("hexToBigInt(%q) = %d, want %d", tt.input, got.Int64(), tt.expected)
		}
	}
}

func TestPendingTxIsSwap(t *testing.T) {
	swap := &PendingTx{Method: "swapExactETHForTokens"}
	if !swap.IsSwap() {
		t.Error("expected IsSwap() = true for known swap method")
	}

	nonSwap := &PendingTx{Method: "unknown"}
	if nonSwap.IsSwap() {
		t.Error("expected IsSwap() = false for unknown method")
	}

	empty := &PendingTx{Method: ""}
	if empty.IsSwap() {
		t.Error("expected IsSwap() = false for empty method")
	}
}

func TestPendingTxGasPriceGwei(t *testing.T) {
	tx := &PendingTx{
		GasPrice: big.NewInt(30_000_000_000), // 30 gwei
	}
	gwei := tx.GasPriceGwei()
	if gwei < 29.9 || gwei > 30.1 {
		t.Errorf("expected ~30 gwei, got %f", gwei)
	}
}

func TestPendingTxGasPriceNil(t *testing.T) {
	tx := &PendingTx{}
	gwei := tx.GasPriceGwei()
	if gwei != 0 {
		t.Errorf("expected 0 gwei for nil gas price, got %f", gwei)
	}
}

func TestNewWatcher(t *testing.T) {
	w := NewWatcher(nil, types.Ethereum)
	if w == nil {
		t.Fatal("expected non-nil watcher")
	}
	if w.PendingCount() != 0 {
		t.Errorf("expected 0 pending, got %d", w.PendingCount())
	}
}

func TestProcessTx(t *testing.T) {
	w := NewWatcher(nil, types.Ethereum)

	txData := map[string]interface{}{
		"hash":     "0xabcdef1234567890",
		"from":     "0x1111111111111111111111111111111111111111",
		"to":       "0x7a250d5630B4cF539739dF2C5dAcb4c659F2488D",
		"value":    "0xde0b6b3a7640000",
		"gasPrice": "0x6fc23ac00",
		"gas":      "0x30d40",
		"input":    "0x7ff36ab5000000000000000000000000",
	}

	tx := w.ProcessTx(txData)
	if tx.Hash != "0xabcdef1234567890" {
		t.Errorf("hash mismatch: %s", tx.Hash)
	}
	if tx.Method != "swapExactETHForTokens" {
		t.Errorf("method mismatch: %s", tx.Method)
	}
	if !tx.IsSwap() {
		t.Error("expected IsSwap() = true")
	}
	if w.PendingCount() != 1 {
		t.Errorf("expected 1 pending, got %d", w.PendingCount())
	}
}

func TestPendingSwaps(t *testing.T) {
	w := NewWatcher(nil, types.Ethereum)

	w.ProcessTx(map[string]interface{}{
		"hash":  "0x001",
		"input": "0x7ff36ab5000000",
	})
	w.ProcessTx(map[string]interface{}{
		"hash":  "0x002",
		"input": "0xdeadbeef000000",
	})
	w.ProcessTx(map[string]interface{}{
		"hash":  "0x003",
		"input": "0x38ed1739000000",
	})

	swaps := w.PendingSwaps()
	if len(swaps) != 2 {
		t.Errorf("expected 2 swaps, got %d", len(swaps))
	}
}

func TestCallbackOnSwap(t *testing.T) {
	w := NewWatcher(nil, types.Ethereum)

	called := false
	w.OnSwapDetected(func(tx *PendingTx) {
		called = true
	})

	w.ProcessTx(map[string]interface{}{
		"hash":  "0xcb001",
		"input": "0x7ff36ab5000000",
	})

	if !called {
		t.Error("expected callback to be called")
	}
}

func TestEviction(t *testing.T) {
	w := NewWatcher(nil, types.Ethereum)
	w.maxPending = 3

	for i := 0; i < 5; i++ {
		w.ProcessTx(map[string]interface{}{
			"hash":  "0x" + string(rune('a'+i)),
			"input": "0xdeadbeef",
		})
	}

	if w.PendingCount() > 3 {
		t.Errorf("expected max 3 pending, got %d", w.PendingCount())
	}
}
