package protocols

import (
	"math"
	"math/rand"
	"strings"
)

// Outcome represents a resolved protocol value for scoring.
type Outcome struct {
	Name  string
	Pool  int
	Share float64
}

// Action represents a protocol action submitted by a team.
type Action struct {
	Protocol string
	Kind     string
	Amount   int
}

// Resolve deterministically simulates protocol outcomes per epoch.
// It returns a map of protocol name -> outcome value.
func Resolve(epoch int, protos []Outcome) map[string]float64 {
	return ResolveWithActions(epoch, protos, nil)
}

// ResolveWithActions simulates protocol outcomes, factoring in aggregate actions.
// Actions nudge outcomes in deterministic ways per protocol to make acts meaningful.
func ResolveWithActions(epoch int, protos []Outcome, actions []Action) map[string]float64 {
	agg := aggregateActions(actions)

	res := make(map[string]float64)
	for _, p := range protos {
		a := agg[strings.ToLower(p.Name)]
		switch p.Name {
		case "DriftSwap":
			res[p.Name] = simulateDriftSwap(epoch, p.Share, a)
		case "VaultLend":
			res[p.Name] = simulateVaultLend(epoch, p.Share, a)
		case "HopGate":
			res[p.Name] = simulateHopGate(epoch, p.Share, a)
		case "MintPark":
			res[p.Name] = simulateMintPark(epoch, p.Share, a)
		default:
			res[p.Name] = fallbackOutcome(epoch, p.Name, p.Pool)
		}
	}
	return res
}

type actionSummary struct {
	buy      int
	sell     int
	lend     int
	withdraw int
	bridge   int
	mint     int
	burn     int
}

func aggregateActions(actions []Action) map[string]actionSummary {
	out := make(map[string]actionSummary)
	for _, act := range actions {
		key := strings.ToLower(act.Protocol)
		s := out[key]
		switch strings.ToLower(act.Kind) {
		case "buy", "swap", "long":
			s.buy += act.Amount
		case "sell", "short":
			s.sell += act.Amount
		case "lend", "deposit":
			s.lend += act.Amount
		case "withdraw", "redeem":
			s.withdraw += act.Amount
		case "bridge", "hop":
			s.bridge += act.Amount
		case "mint":
			s.mint += act.Amount
		case "burn":
			s.burn += act.Amount
		}
		out[key] = s
	}
	return out
}

func fallbackOutcome(epoch int, name string, pool int) float64 {
	seed := int64(epoch)*1337 + int64(len(name))*7 + int64(pool)
	r := rand.New(rand.NewSource(seed))
	jitter := r.Float64()*20 - 10 // -10..+10
	base := float64(pool) / 100.0
	return base + jitter
}

// Simulators: deterministic, no external IO. These are placeholders to unblock wiring.

func simulateDriftSwap(epoch int, share float64, act actionSummary) float64 {
	seed := int64(epoch)*101 + int64(share*10)
	r := rand.New(rand.NewSource(seed))
	vol := 18.0 + r.Float64()*6
	base := 180.0 + math.Sin(float64(epoch))*12
	flow := float64(act.buy-act.sell) / 100.0
	return base + vol + flow
}

func simulateVaultLend(epoch int, share float64, act actionSummary) float64 {
	seed := int64(epoch)*77 + int64(share*5)
	r := rand.New(rand.NewSource(seed))
	spread := 14.0 + r.Float64()*5
	util := float64(act.lend-act.withdraw) / 80.0
	base := 240.0 - float64(epoch)*2 + spread + util
	return base
}

func simulateHopGate(epoch int, share float64, act actionSummary) float64 {
	seed := int64(epoch)*55 + int64(share*3)
	r := rand.New(rand.NewSource(seed))
	latency := r.Float64()*8 - 4
	pressure := float64(act.bridge) / 200.0
	base := 90.0 + latency + pressure
	return base
}

func simulateMintPark(epoch int, share float64, act actionSummary) float64 {
	seed := int64(epoch)*88 + int64(share*4)
	r := rand.New(rand.NewSource(seed))
	demand := r.Float64()*16 - 8
	netMint := float64(act.mint-act.burn) / 150.0
	base := 140.0 + demand + netMint
	return base
}
