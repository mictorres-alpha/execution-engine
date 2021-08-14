package engine

import (
	"context"
	"fmt"
	"log"
	"math/big"
	"sync"
	"time"

	"github.com/mictorres-alpha/execution-engine/internal/rpc"
	"github.com/mictorres-alpha/execution-engine/internal/types"
)

type Engine struct {
	clients   map[types.ChainID]*rpc.Client
	orders    map[string]*types.Order
	results   map[string]*types.ExecutionResult
	mu        sync.RWMutex
	orderChan chan *types.Order
	stopChan  chan struct{}
	running   bool
}

func New() *Engine {
	return &Engine{
		clients:   make(map[types.ChainID]*rpc.Client),
		orders:    make(map[string]*types.Order),
		results:   make(map[string]*types.ExecutionResult),
		orderChan: make(chan *types.Order, 100),
		stopChan:  make(chan struct{}),
	}
}

func (e *Engine) AddClient(chain types.ChainID, client *rpc.Client) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.clients[chain] = client
	log.Printf("[engine] added rpc client for %s", chain)
}

func (e *Engine) GetClient(chain types.ChainID) (*rpc.Client, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	client, ok := e.clients[chain]
	if !ok {
		return nil, fmt.Errorf("no client for chain %s", chain)
	}
	return client, nil
}

func (e *Engine) Start(ctx context.Context) error {
	e.mu.Lock()
	if e.running {
		e.mu.Unlock()
		return fmt.Errorf("engine already running")
	}
	e.running = true
	e.mu.Unlock()

	log.Printf("[engine] starting execution engine with %d chains", len(e.clients))

	go e.processLoop(ctx)
	return nil
}

func (e *Engine) Stop() {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.running {
		return
	}
	close(e.stopChan)
	e.running = false
	log.Printf("[engine] stopped")
}

func (e *Engine) SubmitOrder(order *types.Order) error {
	if order.ID == "" {
		return fmt.Errorf("order ID required")
	}
	if order.IsExpired() {
		return fmt.Errorf("order already expired")
	}

	e.mu.Lock()
	if _, exists := e.orders[order.ID]; exists {
		e.mu.Unlock()
		return fmt.Errorf("order %s already exists", order.ID)
	}
	order.Status = types.Pending
	order.CreatedAt = time.Now()
	e.orders[order.ID] = order
	e.mu.Unlock()

	select {
	case e.orderChan <- order:
		return nil
	default:
		return fmt.Errorf("order queue full")
	}
}

func (e *Engine) GetOrder(id string) (*types.Order, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	order, ok := e.orders[id]
	if !ok {
		return nil, fmt.Errorf("order %s not found", id)
	}
	return order, nil
}

func (e *Engine) GetResult(id string) (*types.ExecutionResult, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	result, ok := e.results[id]
	if !ok {
		return nil, fmt.Errorf("result for %s not found", id)
	}
	return result, nil
}

func (e *Engine) processLoop(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-e.stopChan:
			return
		case order := <-e.orderChan:
			e.executeOrder(ctx, order)
		}
	}
}

func (e *Engine) executeOrder(ctx context.Context, order *types.Order) {
	start := time.Now()
	log.Printf("[engine] executing order %s: %s -> %s on %s",
		order.ID, order.TokenIn, order.TokenOut, order.Chain)

	client, err := e.GetClient(order.Chain)
	if err != nil {
		e.failOrder(order, err, start)
		return
	}

	if order.IsExpired() {
		e.failOrder(order, fmt.Errorf("order expired"), start)
		return
	}

	order.Status = types.Submitted
	order.SubmittedAt = time.Now()

	gasPrice, err := client.GasPrice(ctx)
	if err != nil {
		e.failOrder(order, fmt.Errorf("gas price: %w", err), start)
		return
	}

	gasLimit, err := e.estimateGasForSwap(ctx, client, order)
	if err != nil {
		e.failOrder(order, fmt.Errorf("gas estimate: %w", err), start)
		return
	}

	gasCost := new(big.Int).Mul(gasPrice, new(big.Int).SetUint64(gasLimit))

	result := &types.ExecutionResult{
		OrderID:   order.ID,
		Success:   true,
		GasUsed:   gasLimit,
		GasPrice:  gasPrice,
		AmountIn:  order.AmountIn,
		Timestamp: time.Now(),
		Latency:   time.Since(start),
	}

	_ = gasCost

	e.mu.Lock()
	e.results[order.ID] = result
	order.Status = types.Confirmed
	order.ConfirmedAt = time.Now()
	order.GasUsed = gasLimit
	order.GasPrice = gasPrice
	e.mu.Unlock()

	log.Printf("[engine] order %s executed in %v (gas: %d, price: %s gwei)",
		order.ID, result.Latency, gasLimit,
		new(big.Float).Quo(new(big.Float).SetInt(gasPrice), new(big.Float).SetFloat64(1e9)).Text('f', 2))
}

func (e *Engine) estimateGasForSwap(ctx context.Context, client *rpc.Client, order *types.Order) (uint64, error) {
	switch order.Type {
	case types.Market:
		return 180000, nil
	case types.Limit:
		return 200000, nil
	case types.TWAP:
		return 250000, nil
	default:
		return 200000, nil
	}
}

func (e *Engine) failOrder(order *types.Order, err error, start time.Time) {
	e.mu.Lock()
	defer e.mu.Unlock()

	order.Status = types.Failed
	order.Error = err.Error()

	e.results[order.ID] = &types.ExecutionResult{
		OrderID:   order.ID,
		Success:   false,
		Error:     err.Error(),
		Timestamp: time.Now(),
		Latency:   time.Since(start),
	}

	log.Printf("[engine] order %s failed: %v", order.ID, err)
}

func (e *Engine) PendingCount() int {
	e.mu.RLock()
	defer e.mu.RUnlock()
	count := 0
	for _, o := range e.orders {
		if o.Status == types.Pending || o.Status == types.Submitted {
			count++
		}
	}
	return count
}

func (e *Engine) Stats() map[string]int {
	e.mu.RLock()
	defer e.mu.RUnlock()

	stats := map[string]int{
		"total":     len(e.orders),
		"pending":   0,
		"confirmed": 0,
		"failed":    0,
	}

	for _, o := range e.orders {
		switch o.Status {
		case types.Pending, types.Submitted:
			stats["pending"]++
		case types.Confirmed, types.Filled:
			stats["confirmed"]++
		case types.Failed:
			stats["failed"]++
		}
	}
	return stats
}
