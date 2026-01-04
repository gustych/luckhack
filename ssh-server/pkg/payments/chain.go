package payments

import (
	"context"
	"time"
)

// ChainConfig describes how to watch for payments on-chain.
type ChainConfig struct {
	RPCURL        string
	Receiver      string
	Confirmations int
	PollInterval  time.Duration
	ChainID       int64
}

// ChainMonitor is a stub watcher; it calls back on a fixed interval.
// Replace with a real implementation when RPC access is available.
type ChainMonitor struct {
	cfg ChainConfig
}

// NewChainMonitor builds a stub monitor.
func NewChainMonitor(cfg ChainConfig) *ChainMonitor {
	if cfg.PollInterval == 0 {
		cfg.PollInterval = 15 * time.Second
	}
	return &ChainMonitor{cfg: cfg}
}

// Start begins a polling loop; this stub only calls the callback with nil data.
func (m *ChainMonitor) Start(ctx context.Context, onConfirm func(teamID, txHash string)) {
	ticker := time.NewTicker(m.cfg.PollInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			// Stub: no real RPC; would check mempool/receipts here.
			_ = onConfirm // placeholder to avoid unused parameter
		}
	}
}
