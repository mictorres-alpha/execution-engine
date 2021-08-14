package engine

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/mictorres-alpha/execution-engine/internal/types"
)

func TestNewEngine(t *testing.T) {
	e := New()
	if e == nil {
		t.Fatal("expected non-nil engine")
	}
	stats := e.Stats()
	if stats["total"] != 0 {
		t.Errorf("expected 0 total orders, got %d", stats["total"])
	}
}

func TestSubmitOrder(t *testing.T) {
	e := New()
	ctx := context.Background()
	_ = e.Start(ctx)
	defer e.Stop()

	order := &types.Order{
		ID:       "test-001",
		Chain:    types.Ethereum,
		TokenIn:  "WETH",
		TokenOut: "USDC",
		AmountIn: big.NewInt(1e18),
		Side:     types.Buy,
		Type:     types.Market,
		Deadline: time.Now().Add(5 * time.Minute),
	}

	err := e.SubmitOrder(order)
	if err != nil {
		t.Fatalf("submit order: %v", err)
	}

	got, err := e.GetOrder("test-001")
	if err != nil {
		t.Fatalf("get order: %v", err)
	}
	if got.TokenIn != "WETH" {
		t.Errorf("expected WETH, got %s", got.TokenIn)
	}
}

func TestDuplicateOrder(t *testing.T) {
	e := New()
	ctx := context.Background()
	_ = e.Start(ctx)
	defer e.Stop()

	order := &types.Order{
		ID:       "dupe-001",
		Chain:    types.Ethereum,
		TokenIn:  "WETH",
		TokenOut: "USDC",
		AmountIn: big.NewInt(1e18),
		Deadline: time.Now().Add(5 * time.Minute),
	}

	_ = e.SubmitOrder(order)
	err := e.SubmitOrder(order)
	if err == nil {
		t.Error("expected error for duplicate order")
	}
}

func TestExpiredOrder(t *testing.T) {
	e := New()
	ctx := context.Background()
	_ = e.Start(ctx)
	defer e.Stop()

	order := &types.Order{
		ID:       "expired-001",
		Chain:    types.Ethereum,
		TokenIn:  "WETH",
		TokenOut: "USDC",
		AmountIn: big.NewInt(1e18),
		Deadline: time.Now().Add(-1 * time.Minute),
	}

	err := e.SubmitOrder(order)
	if err == nil {
		t.Error("expected error for expired order")
	}
}

func TestEmptyID(t *testing.T) {
	e := New()
	ctx := context.Background()
	_ = e.Start(ctx)
	defer e.Stop()

	order := &types.Order{
		Chain:    types.Ethereum,
		TokenIn:  "WETH",
		TokenOut: "USDC",
	}
	err := e.SubmitOrder(order)
	if err == nil {
		t.Error("expected error for empty ID")
	}
}

func TestGetNonexistentOrder(t *testing.T) {
	e := New()
	_, err := e.GetOrder("nonexistent")
	if err == nil {
		t.Error("expected error for nonexistent order")
	}
}

func TestStats(t *testing.T) {
	e := New()
	stats := e.Stats()
	if stats["total"] != 0 {
		t.Errorf("expected 0 total, got %d", stats["total"])
	}
	if stats["pending"] != 0 {
		t.Errorf("expected 0 pending, got %d", stats["pending"])
	}
}

func TestPendingCount(t *testing.T) {
	e := New()
	ctx := context.Background()
	_ = e.Start(ctx)
	defer e.Stop()

	count := e.PendingCount()
	if count != 0 {
		t.Errorf("expected 0 pending, got %d", count)
	}
}
