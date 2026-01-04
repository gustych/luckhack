package auction

import (
	"testing"
	"time"
)

func TestSealedUniform(t *testing.T) {
	now := time.Now()
	bids := []Bid{
		{TeamID: "A", Item: "OracleQuerySlot", Amount: 18, Time: now},
		{TeamID: "B", Item: "OracleQuerySlot", Amount: 22, Time: now.Add(1 * time.Second)},
		{TeamID: "A", Item: "OracleQuerySlot", Amount: 19, Time: now.Add(2 * time.Second)}, // ignored (lower than A's best)
		{TeamID: "C", Item: "OracleQuerySlot", Amount: 15, Time: now.Add(3 * time.Second)},
	}

	res, err := SealedUniform(bids, 2)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}

	if res.ClearingBid != 19 {
		t.Fatalf("clearing bid mismatch: %v", res.ClearingBid)
	}

	if len(res.Winners) != 2 {
		t.Fatalf("winner count mismatch: %d", len(res.Winners))
	}
}
