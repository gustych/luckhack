package bounty

import "testing"

func TestSubmitKeepsBest(t *testing.T) {
	m := NewManager()
	_ = m.AddBounty(Bounty{ID: "b1", Title: "Calibration", RewardMT: 200})

	// First submission
	sub, err := m.Submit("b1", "teamA", "p1", 0.7)
	if err != nil {
		t.Fatalf("submit failed: %v", err)
	}
	if !sub.Verified {
		t.Fatalf("expected verified")
	}

	// Lower score should not replace
	_, _ = m.Submit("b1", "teamA", "p2", 0.5)
	latest := m.Latest("teamA", 1)[0]
	if latest.Score != 0.7 {
		t.Fatalf("kept wrong score: %v", latest.Score)
	}

	// Higher score replaces
	_, _ = m.Submit("b1", "teamA", "p3", 0.9)
	latest = m.Latest("teamA", 1)[0]
	if latest.Score != 0.9 {
		t.Fatalf("expected upgraded score, got %v", latest.Score)
	}
}

func TestValidator(t *testing.T) {
	m := NewManager()
	_ = m.AddBounty(Bounty{
		ID:       "b2",
		Title:    "Non-empty payload",
		RewardMT: 100,
		Validator: func(payload string, _ float64) bool {
			return payload != ""
		},
	})

	sub, err := m.Submit("b2", "teamA", "", 0.1)
	if err != nil {
		t.Fatalf("submit failed: %v", err)
	}
	if sub.Verified {
		t.Fatalf("expected validator to mark unverified")
	}
}
