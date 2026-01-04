package bounty

import (
	"errors"
	"sort"
	"sync"
	"time"
)

// Status represents bounty lifecycle.
type Status string

const (
	StatusOpen   Status = "open"
	StatusClosed Status = "closed"
)

// Bounty describes an auto-verified task with a fixed MT pool.
type Bounty struct {
	ID        string
	Title     string
	RewardMT  int
	Metric    string        // e.g., "calibration", "discovery", "efficiency"
	CreatedAt time.Time
	ClosesAt  time.Time
	Status    Status
	Validator func(payload string, score float64) bool
}

// Submission is a team's attempt at a bounty.
type Submission struct {
	BountyID  string
	TeamID    string
	Payload   string
	Score     float64
	Verified  bool
	CreatedAt time.Time
}

// Manager keeps bounties and submissions in-memory (JSON persistence can wrap this).
type Manager struct {
	mu          sync.RWMutex
	bounties    map[string]*Bounty
	submissions []Submission
	perTeamCap  int // max submissions per team per bounty; 0 = unlimited, keep best
}

// NewManager creates a bounty manager.
func NewManager() *Manager {
	return &Manager{
		bounties:   make(map[string]*Bounty),
		perTeamCap: 1,
	}
}

// AddBounty registers a new bounty.
func (m *Manager) AddBounty(b Bounty) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if b.ID == "" {
		return errors.New("bounty id required")
	}
	if _, exists := m.bounties[b.ID]; exists {
		return errors.New("bounty already exists")
	}
	if b.Status == "" {
		b.Status = StatusOpen
	}
	if b.CreatedAt.IsZero() {
		b.CreatedAt = time.Now()
	}
	m.bounties[b.ID] = &b
	return nil
}

// ListOpen returns currently open bounties.
func (m *Manager) ListOpen() []Bounty {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var list []Bounty
	for _, b := range m.bounties {
		if b.Status == StatusOpen {
			list = append(list, *b)
		}
	}

	sort.Slice(list, func(i, j int) bool {
		return list[i].CreatedAt.Before(list[j].CreatedAt)
	})

	return list
}

// Submit records a submission; replaces previous if better score.
func (m *Manager) Submit(bountyID, teamID, payload string, score float64) (Submission, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	b, ok := m.bounties[bountyID]
	if !ok {
		return Submission{}, errors.New("unknown bounty")
	}
	if b.Status != StatusOpen {
		return Submission{}, errors.New("bounty closed")
	}

	sub := Submission{
		BountyID:  bountyID,
		TeamID:    teamID,
		Payload:   payload,
		Score:     score,
		CreatedAt: time.Now(),
	}

	if b.Validator != nil {
		sub.Verified = b.Validator(payload, score)
	} else {
		sub.Verified = true
	}

	// Enforce per-team cap: keep best score (higher wins).
	replaced := false
	for i, existing := range m.submissions {
		if existing.BountyID == bountyID && existing.TeamID == teamID {
			if score > existing.Score {
				m.submissions[i] = sub
			}
			replaced = true
			break
		}
	}
	if !replaced {
		m.submissions = append(m.submissions, sub)
	}

	return sub, nil
}

// Latest returns last N submissions for a team across all bounties.
func (m *Manager) Latest(teamID string, limit int) []Submission {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var list []Submission
	for _, s := range m.submissions {
		if s.TeamID == teamID {
			list = append(list, s)
		}
	}

	sort.Slice(list, func(i, j int) bool {
		return list[i].CreatedAt.After(list[j].CreatedAt)
	})

	if limit > 0 && len(list) > limit {
		list = list[:limit]
	}

	return list
}

// Close marks a bounty closed (no further submissions).
func (m *Manager) Close(bountyID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	b, ok := m.bounties[bountyID]
	if !ok {
		return errors.New("unknown bounty")
	}
	b.Status = StatusClosed
	return nil
}
