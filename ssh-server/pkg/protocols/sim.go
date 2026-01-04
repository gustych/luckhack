package protocols

import (
	"math/rand"
	"time"
)

// Outcome represents a resolved protocol value for scoring.
type Outcome struct {
	Name    string
	Value   float64
	Pool    int
	Share   float64
}

// Resolve deterministically simulates protocol outcomes per epoch.
// It returns a map of protocol name -> outcome value.
func Resolve(epoch int, protos []Outcome) map[string]float64 {
	res := make(map[string]float64)
	for _, p := range protos {
		seed := int64(epoch)*1337 + int64(len(p.Name))*7 + int64(p.Pool)
		r := rand.New(rand.NewSource(seed))
		jitter := r.Float64()*20 - 10 // -10..+10
		base := float64(p.Pool) / 100.0
		res[p.Name] = base + jitter
	}
	return res
}
