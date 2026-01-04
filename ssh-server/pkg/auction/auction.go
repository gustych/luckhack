package auction

import (
	"errors"
	"sort"
	"time"
)

// Bid represents a sealed bid in MT for an item.
type Bid struct {
	TeamID string
	Item   string
	Amount float64
	Time   time.Time
}

// Result captures clearing info for a sealed-bid, uniform-price auction.
type Result struct {
	Item        string
	ClearingBid float64
	Winners     []string
}

// SealedUniform clears bids with per-team cap (one win per team).
func SealedUniform(bids []Bid, supply int) (Result, error) {
	if supply <= 0 {
		return Result{}, errors.New("supply must be > 0")
	}
	if len(bids) == 0 {
		return Result{}, errors.New("no bids")
	}
	// Sort by amount desc, then earliest time (to stabilize ties).
	sort.Slice(bids, func(i, j int) bool {
		if bids[i].Amount == bids[j].Amount {
			return bids[i].Time.Before(bids[j].Time)
		}
		return bids[i].Amount > bids[j].Amount
	})

	// Deduplicate per team (highest bid counts).
	seen := map[string]bool{}
	var filtered []Bid
	for _, b := range bids {
		if seen[b.TeamID] {
			continue
		}
		seen[b.TeamID] = true
		filtered = append(filtered, b)
	}

	if len(filtered) == 0 {
		return Result{}, errors.New("no eligible bids")
	}

	// Winners are top N; clearing price is last winner amount.
	winCount := supply
	if winCount > len(filtered) {
		winCount = len(filtered)
	}
	winners := filtered[:winCount]
	clearing := winners[len(winners)-1].Amount

	var winnerIDs []string
	for _, w := range winners {
		winnerIDs = append(winnerIDs, w.TeamID)
	}

	return Result{
		Item:        filtered[0].Item,
		ClearingBid: clearing,
		Winners:     winnerIDs,
	}, nil
}
