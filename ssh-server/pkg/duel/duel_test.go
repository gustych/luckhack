package duel

import "testing"

func TestQueuePairsFIFO(t *testing.T) {
	q := NewQueue(1)
	_ = q.Enqueue("A", 10)
	_ = q.Enqueue("B", 10)

	match, ok := q.PopMatch()
	if !ok {
		t.Fatalf("expected match")
	}
	if match.Teams[0] != "A" || match.Teams[1] != "B" {
		t.Fatalf("wrong pairing: %v", match.Teams)
	}
}

func TestPerTeamCap(t *testing.T) {
	q := NewQueue(1)
	if err := q.Enqueue("A", 10); err != nil {
		t.Fatalf("enqueue failed: %v", err)
	}
	if err := q.Enqueue("A", 10); err == nil {
		t.Fatalf("expected cap error")
	}
}
