package protocols

import (
	"math"
	"math/rand"
)

// Outcome represents a resolved protocol value for scoring.
type Outcome struct {
	Name  string
	Pool  int
	Share float64
}

// Resolve deterministically simulates protocol outcomes per epoch.
// It returns a map of protocol name -> outcome value.
func Resolve(epoch int, protos []Outcome) map[string]float64 {
	res := make(map[string]float64)
	for _, p := range protos {
		switch p.Name {
		case "DriftSwap":
			res[p.Name] = simulateDriftSwap(epoch, p.Share)
		case "VaultLend":
			res[p.Name] = simulateVaultLend(epoch, p.Share)
		case "HopGate":
			res[p.Name] = simulateHopGate(epoch, p.Share)
		case "MintPark":
			res[p.Name] = simulateMintPark(epoch, p.Share)
		default:
			res[p.Name] = fallbackOutcome(epoch, p.Name, p.Pool)
		}
	}
	return res
}

func fallbackOutcome(epoch int, name string, pool int) float64 {
	seed := int64(epoch)*1337 + int64(len(name))*7 + int64(pool)
	r := rand.New(rand.NewSource(seed))
	jitter := r.Float64()*20 - 10 // -10..+10
	base := float64(pool) / 100.0
	return base + jitter
}

// Simulators: deterministic, no external IO. These are placeholders to unblock wiring.

func simulateDriftSwap(epoch int, share float64) float64 {
	seed := int64(epoch)*101 + int64(share*10)
	r := rand.New(rand.NewSource(seed))
	vol := 18.0 + r.Float64()*6
	base := 180.0 + math.Sin(float64(epoch))*12
	return base + vol
}

func simulateVaultLend(epoch int, share float64) float64 {
	seed := int64(epoch)*77 + int64(share*5)
	r := rand.New(rand.NewSource(seed))
	spread := 14.0 + r.Float64()*5
	base := 240.0 - float64(epoch)*2 + spread
	return base
}

func simulateHopGate(epoch int, share float64) float64 {
	seed := int64(epoch)*55 + int64(share*3)
	r := rand.New(rand.NewSource(seed))
	latency := r.Float64()*8 - 4
	base := 90.0 + latency
	return base
}

func simulateMintPark(epoch int, share float64) float64 {
	seed := int64(epoch)*88 + int64(share*4)
	r := rand.New(rand.NewSource(seed))
	demand := r.Float64()*16 - 8
	base := 140.0 + demand
	return base
}
