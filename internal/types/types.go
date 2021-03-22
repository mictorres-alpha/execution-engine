package types

import (
	"fmt"
	"math/big"
	"time"
)

type ChainID int

const (
	Ethereum ChainID = 1
	Arbitrum ChainID = 42161
	Optimism ChainID = 10
	Base     ChainID = 8453
)

func (c ChainID) String() string {
	switch c {
	case Ethereum:
		return "ethereum"
	case Arbitrum:
		return "arbitrum"
	case Optimism:
		return "optimism"
	case Base:
		return "base"
	default:
		return fmt.Sprintf("chain-%d", int(c))
	}
}

type OrderSide int

const (
	Buy OrderSide = iota
	Sell
)

type OrderType int

const (
	Market OrderType = iota
	Limit
	TWAP
	Iceberg
)

type OrderStatus int

const (
	Pending OrderStatus = iota
	Submitted
	Confirmed
	PartialFill
	Filled
	Failed
	Cancelled
)

func (s OrderStatus) String() string {
	names := []string{"pending", "submitted", "confirmed", "partial", "filled", "failed", "cancelled"}
	if int(s) < len(names) {
		return names[s]
	}
	return "unknown"
}

type Order struct {
	ID            string
	Chain         ChainID
	TokenIn       string
	TokenOut      string
	AmountIn      *big.Int
	MinAmountOut  *big.Int
	Side          OrderSide
	Type          OrderType
	Status        OrderStatus
	MaxSlippageBps int
	Deadline      time.Time
	CreatedAt     time.Time
	SubmittedAt   time.Time
	ConfirmedAt   time.Time
	TxHash        string
	GasUsed       uint64
	GasPrice      *big.Int
	Error         string
	Metadata      map[string]string
}

func (o *Order) IsExpired() bool {
	return !o.Deadline.IsZero() && time.Now().After(o.Deadline)
}

func (o *Order) AgeSince(ref time.Time) time.Duration {
	return time.Since(ref)
}

type ExecutionResult struct {
	OrderID      string
	Success      bool
	TxHash       string
	BlockNumber  uint64
	GasUsed      uint64
	GasPrice     *big.Int
	AmountIn     *big.Int
	AmountOut    *big.Int
	EffectivePrice float64
	SlippageBps  float64
	Error        string
	Timestamp    time.Time
	Latency      time.Duration
}

func (r *ExecutionResult) GasCostWei() *big.Int {
	if r.GasPrice == nil {
		return big.NewInt(0)
	}
	return new(big.Int).Mul(r.GasPrice, new(big.Int).SetUint64(r.GasUsed))
}

type PoolReserves struct {
	Pool     string
	Token0   string
	Token1   string
	Reserve0 *big.Int
	Reserve1 *big.Int
	Fee      int
	Block    uint64
}

type GasEstimate struct {
	Chain     ChainID
	BaseFee   *big.Int
	PriorityFee *big.Int
	GasLimit  uint64
	Timestamp time.Time
}

func (g *GasEstimate) TotalGwei() float64 {
	total := new(big.Int).Add(g.BaseFee, g.PriorityFee)
	gwei := new(big.Float).Quo(new(big.Float).SetInt(total), new(big.Float).SetFloat64(1e9))
	f, _ := gwei.Float64()
	return f
}
