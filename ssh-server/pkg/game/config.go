package game

import (
	"encoding/json"
	"fmt"
	"os"
)

const fallbackConfigJSON = `{
  "protocols": [
    { "name": "DriftSwap", "cat": "DEX", "pool": 12000, "base_ev": 180, "base_sd": 95, "cost": 0.002 },
    { "name": "VaultLend", "cat": "LEND", "pool": 18000, "base_ev": 240, "base_sd": 70, "cost": 0.003 },
    { "name": "HopGate", "cat": "BRIDGE", "pool": 9000, "base_ev": 90, "base_sd": 120, "cost": 0.001 },
    { "name": "MintPark", "cat": "NFT", "pool": 11000, "base_ev": 140, "base_sd": 80, "cost": 0.002 }
  ],
  "economics": { "start_mt": 120, "start_at": 75, "gas_base": 0.001 }
}`

// LoadDefault tries configs/game_rules.json on disk, else falls back to embedded JSON.
func LoadDefault() (Config, error) {
	if cfg, err := LoadFile("configs/game_rules.json"); err == nil {
		return cfg, nil
	}
	return parseConfigBytes([]byte(fallbackConfigJSON))
}

// LoadFile loads configuration from a file path.
func LoadFile(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config: %w", err)
	}
	return parseConfigBytes(data)
}

func parseConfigBytes(b []byte) (Config, error) {
	var cfg Config
	if err := json.Unmarshal(b, &cfg); err != nil {
		return Config{}, fmt.Errorf("decode config: %w", err)
	}
	return cfg, nil
}
