package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/mictorres-alpha/execution-engine/internal/config"
	"github.com/mictorres-alpha/execution-engine/internal/engine"
	"github.com/mictorres-alpha/execution-engine/internal/mempool"
	"github.com/mictorres-alpha/execution-engine/internal/metrics"
	"github.com/mictorres-alpha/execution-engine/internal/rpc"
	"github.com/mictorres-alpha/execution-engine/internal/types"
)

func main() {
	configPath := flag.String("config", "", "path to config file")
	flag.Parse()

	var cfg *config.Config
	var err error

	if *configPath != "" {
		cfg, err = config.LoadConfig(*configPath)
		if err != nil {
			log.Fatalf("failed to load config: %v", err)
		}
	} else {
		cfg = config.DefaultConfig()
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	eng := engine.New()
	met := metrics.New()

	for chainName, chainCfg := range cfg.Chains {
		if chainCfg.RPCURL == "" {
			log.Printf("skipping %s: no RPC URL configured", chainName)
			continue
		}

		chainID := cfg.GetChainID(chainName)
		client := rpc.NewClient(chainCfg.RPCURL, chainID)
		eng.AddClient(chainID, client)

		block, err := client.BlockNumber(ctx)
		if err != nil {
			log.Printf("warning: %s RPC check failed: %v", chainName, err)
		} else {
			log.Printf("%s connected (block: %d)", chainName, block)
		}

		if cfg.Mempool.Enabled {
			watcher := mempool.NewWatcher(client, chainID)
			watcher.OnSwapDetected(func(tx *mempool.PendingTx) {
				log.Printf("[mempool] swap detected: %s %s (gas: %.1f gwei)",
					tx.Method, tx.Hash[:10], tx.GasPriceGwei())
				met.RecordGasPrice(tx.GasPriceGwei())
			})
			go watcher.Watch(ctx, cfg.MempoolPollDuration())
		}
	}

	if err := eng.Start(ctx); err != nil {
		log.Fatalf("engine start failed: %v", err)
	}

	_ = met
	_ = types.Ethereum

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	log.Println("execution engine running (ctrl+c to stop)")

	sig := <-sigChan
	log.Printf("received %v, shutting down...", sig)

	eng.Stop()
	cancel()

	stats := eng.Stats()
	fmt.Printf("\nFinal stats: %+v\n", stats)
	fmt.Printf("Metrics: %+v\n", met.Summary())
}
