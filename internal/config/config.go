package config

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/mictorres-alpha/execution-engine/internal/types"
)

type Config struct {
	Chains       map[string]ChainConfig `json:"chains"`
	Engine       EngineConfig           `json:"engine"`
	Mempool      MempoolConfig          `json:"mempool"`
	Metrics      MetricsConfig          `json:"metrics"`
}

type ChainConfig struct {
	RPCURL     string `json:"rpc_url"`
	ChainID    int    `json:"chain_id"`
	BlockTime  int    `json:"block_time_ms"`
	GasBuffer  int    `json:"gas_buffer_pct"`
}

type EngineConfig struct {
	MaxPendingOrders int `json:"max_pending_orders"`
	OrderTimeout     int `json:"order_timeout_sec"`
	MaxSlippageBps   int `json:"max_slippage_bps"`
	RetryAttempts    int `json:"retry_attempts"`
	RetryDelay       int `json:"retry_delay_ms"`
}

type MempoolConfig struct {
	Enabled      bool `json:"enabled"`
	PollInterval int  `json:"poll_interval_ms"`
	MaxTracked   int  `json:"max_tracked"`
}

type MetricsConfig struct {
	Enabled bool   `json:"enabled"`
	Port    int    `json:"port"`
	Path    string `json:"path"`
}

func DefaultConfig() *Config {
	return &Config{
		Chains: map[string]ChainConfig{
			"ethereum": {
				RPCURL:    os.Getenv("ETH_RPC_URL"),
				ChainID:   1,
				BlockTime: 12000,
				GasBuffer: 20,
			},
			"arbitrum": {
				RPCURL:    os.Getenv("ARB_RPC_URL"),
				ChainID:   42161,
				BlockTime: 250,
				GasBuffer: 10,
			},
		},
		Engine: EngineConfig{
			MaxPendingOrders: 100,
			OrderTimeout:     300,
			MaxSlippageBps:   100,
			RetryAttempts:    3,
			RetryDelay:       1000,
		},
		Mempool: MempoolConfig{
			Enabled:      true,
			PollInterval: 500,
			MaxTracked:   10000,
		},
		Metrics: MetricsConfig{
			Enabled: true,
			Port:    9090,
			Path:    "/metrics",
		},
	}
}

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	cfg := DefaultConfig()
	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	return cfg, nil
}

func (c *Config) GetChainID(name string) types.ChainID {
	if cc, ok := c.Chains[name]; ok {
		return types.ChainID(cc.ChainID)
	}
	return types.Ethereum
}

func (c *Config) GetRPCURL(name string) string {
	if cc, ok := c.Chains[name]; ok {
		return cc.RPCURL
	}
	return ""
}

func (c *Config) OrderTimeoutDuration() time.Duration {
	return time.Duration(c.Engine.OrderTimeout) * time.Second
}

func (c *Config) MempoolPollDuration() time.Duration {
	return time.Duration(c.Mempool.PollInterval) * time.Millisecond
}

func (c *Config) RetryDelayDuration() time.Duration {
	return time.Duration(c.Engine.RetryDelay) * time.Millisecond
}
