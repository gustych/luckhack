package game

// ProtocolConfig defines a single protocol's base parameters.
type ProtocolConfig struct {
	Name   string  `json:"name"`
	Cat    string  `json:"cat"`
	Pool   int     `json:"pool"`
	BaseEV int     `json:"base_ev"`
	BaseSD int     `json:"base_sd"`
	Cost   float64 `json:"cost"`
}

// EconomicsConfig defines starting balances and baseline gas.
type EconomicsConfig struct {
	StartMT int     `json:"start_mt"`
	StartAT int     `json:"start_at"`
	GasBase float64 `json:"gas_base"`
}

// Config is the full game configuration.
type Config struct {
	Protocols []ProtocolConfig `json:"protocols"`
	Economics EconomicsConfig  `json:"economics"`
}

// Forecast captures a probabilistic prediction for a protocol.
type Forecast struct {
	EV int
	SD int
}

// ProtocolState represents live per-protocol state within an epoch.
type ProtocolState struct {
	Config   ProtocolConfig
	Share    float64
	Actions  int
	Forecast *Forecast
}

// Action represents a submitted action for accounting purposes.
type Action struct {
	Protocol string
	Kind     string
	Amount   int
}

// Snapshot is a read-only view of game state for the UI.
type Snapshot struct {
	Epoch     int
	Protocols []ProtocolState
	AT        int
	MT        int
	Gas       float64
	Cost      float64
}
