package duel

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

// Match represents a duel between two teams.
type Match struct {
	ID        string
	Teams     [2]string
	EntryMT   int
	CreatedAt time.Time
	Status    string // "queued", "active", "settled"
}

// Queue pairs teams FIFO with a per-team cap.
type Queue struct {
	mu          sync.Mutex
	waiting     []queued
	maxPerTeam  int
	nextMatchID int
}

type queued struct {
	TeamID  string
	EntryMT int
	When    time.Time
}

// NewQueue creates a duel queue with a per-team cap (0 = unlimited).
func NewQueue(maxPerTeam int) *Queue {
	return &Queue{maxPerTeam: maxPerTeam}
}

// Enqueue adds a team to the queue.
func (q *Queue) Enqueue(teamID string, entryMT int) error {
	q.mu.Lock()
	defer q.mu.Unlock()

	if q.maxPerTeam > 0 {
		count := 0
		for _, w := range q.waiting {
			if w.TeamID == teamID {
				count++
			}
		}
		if count >= q.maxPerTeam {
			return errors.New("team already queued")
		}
	}

	q.waiting = append(q.waiting, queued{
		TeamID:  teamID,
		EntryMT: entryMT,
		When:    time.Now(),
	})
	return nil
}

// PopMatch returns the next available match (pair).
func (q *Queue) PopMatch() (Match, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()

	if len(q.waiting) < 2 {
		return Match{}, false
	}

	a, b := q.waiting[0], q.waiting[1]
	q.waiting = q.waiting[2:]

	q.nextMatchID++
	m := Match{
		ID:        fmt.Sprintf("duel_%s_%d", time.Now().Format("150405"), q.nextMatchID),
		Teams:     [2]string{a.TeamID, b.TeamID},
		EntryMT:   a.EntryMT + b.EntryMT,
		CreatedAt: time.Now(),
		Status:    "active",
	}
	return m, true
}

// WaitingCount returns number of queued entries.
func (q *Queue) WaitingCount() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.waiting)
}
