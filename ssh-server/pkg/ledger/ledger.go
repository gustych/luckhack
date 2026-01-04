package ledger

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	"luckhack-ssh/pkg/storage"
)

// Token represents either AT (Access Token) or MT (Merit Token).
type Token string

const (
	TokenAT Token = "AT"
	TokenMT Token = "MT"
)

var (
	// ErrUnknownToken is returned when a token outside AT/MT is used.
	ErrUnknownToken = errors.New("unknown token")
	// ErrInsufficientBalance is returned when a debit would push balance negative.
	ErrInsufficientBalance = errors.New("insufficient balance")
)

// Balance tracks AT/MT for a team.
type Balance struct {
	AT int `json:"at"`
	MT int `json:"mt"`
}

// Entry represents a single ledger mutation.
type Entry struct {
	ID        string    `json:"id"`
	TeamID    string    `json:"team_id"`
	Token     Token     `json:"token"`
	Delta     int       `json:"delta"`
	Balance   Balance   `json:"balance"` // balance after applying delta
	Reason    string    `json:"reason"`
	Ref       string    `json:"ref,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// Registry is an append-only ledger persisted to JSON.
type Registry struct {
	mu       sync.RWMutex
	entries  []Entry
	balances map[string]Balance // teamID -> balance
	filepath string
	store    storage.LedgerRepository
}

// NewRegistry loads an on-disk ledger or initializes an empty one.
func NewRegistry(filepath string) (*Registry, error) {
	r := &Registry{
		entries:  make([]Entry, 0),
		balances: make(map[string]Balance),
		filepath: filepath,
		store:    nil,
	}

	if err := r.Load(); err != nil {
		if os.IsNotExist(err) {
			return r, nil
		}
		return nil, err
	}

	return r, nil
}

// UseStore switches the ledger to a storage-backed repository (disables JSON persistence).
func (r *Registry) UseStore(store storage.LedgerRepository) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.store = store
	r.filepath = ""
	r.entries = nil
	r.balances = make(map[string]Balance)
}

// Load reads the ledger file and rebuilds balances.
func (r *Registry) Load() error {
	if r.filepath == "" || r.store != nil {
		return nil
	}

	data, err := os.ReadFile(r.filepath)
	if err != nil {
		return err
	}

	var entries []Entry
	if err := json.Unmarshal(data, &entries); err != nil {
		return fmt.Errorf("failed to unmarshal ledger: %w", err)
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	r.entries = entries
	r.balances = make(map[string]Balance)

	for _, e := range entries {
		bal := r.balances[e.TeamID]
		switch e.Token {
		case TokenAT:
			bal.AT += e.Delta
		case TokenMT:
			bal.MT += e.Delta
		default:
			return ErrUnknownToken
		}
		r.balances[e.TeamID] = bal
	}

	return nil
}

// saveUnlocked writes the full entry list to disk. Caller must hold a lock.
func (r *Registry) saveUnlocked() error {
	if r.store != nil || r.filepath == "" {
		return nil
	}

	data, err := json.MarshalIndent(r.entries, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal ledger: %w", err)
	}

	if err := os.WriteFile(r.filepath, data, 0600); err != nil {
		return fmt.Errorf("failed to write ledger file: %w", err)
	}

	return nil
}

// EnsureTeamBalance seeds a team with starting balances if missing.
func (r *Registry) EnsureTeamBalance(teamID string, seed Balance, reason string) (Balance, bool, error) {
	if r.store != nil {
		r.mu.Lock()
		defer r.mu.Unlock()

		ctx := context.Background()
		existing, err := r.store.ListByTeam(ctx, teamID, 1)
		if err != nil {
			return Balance{}, false, err
		}
		if len(existing) > 0 {
			last := existing[0]
			return Balance{AT: last.BalanceAT, MT: last.BalanceMT}, false, nil
		}

		now := time.Now()
		bal := Balance{}

		if seed.AT != 0 {
			bal.AT = seed.AT
			entry := Entry{
				ID:        randomID(),
				TeamID:    teamID,
				Token:     TokenAT,
				Delta:     seed.AT,
				Balance:   Balance{AT: bal.AT, MT: bal.MT},
				Reason:    reason,
				CreatedAt: now,
			}
			if err := r.store.Append(ctx, toStorageEntry(entry)); err != nil {
				return Balance{}, false, err
			}
		}

		if seed.MT != 0 {
			bal.MT = seed.MT
			entry := Entry{
				ID:        randomID(),
				TeamID:    teamID,
				Token:     TokenMT,
				Delta:     seed.MT,
				Balance:   Balance{AT: bal.AT, MT: bal.MT},
				Reason:    reason,
				CreatedAt: now,
			}
			if err := r.store.Append(ctx, toStorageEntry(entry)); err != nil {
				return Balance{}, false, err
			}
		}

		return bal, true, nil
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if bal, ok := r.balances[teamID]; ok {
		return bal, false, nil
	}

	now := time.Now()
	bal := Balance{}

	if seed.AT != 0 {
		bal.AT = seed.AT
		r.entries = append(r.entries, Entry{
			ID:        randomID(),
			TeamID:    teamID,
			Token:     TokenAT,
			Delta:     seed.AT,
			Balance:   Balance{AT: bal.AT, MT: bal.MT},
			Reason:    reason,
			CreatedAt: now,
		})
	}

	if seed.MT != 0 {
		bal.MT = seed.MT
		r.entries = append(r.entries, Entry{
			ID:        randomID(),
			TeamID:    teamID,
			Token:     TokenMT,
			Delta:     seed.MT,
			Balance:   Balance{AT: bal.AT, MT: bal.MT},
			Reason:    reason,
			CreatedAt: now,
		})
	}

	r.balances[teamID] = bal

	if err := r.saveUnlocked(); err != nil {
		return Balance{}, false, err
	}

	return bal, true, nil
}

// GetBalance returns the current AT/MT balance for a team.
func (r *Registry) GetBalance(teamID string) Balance {
	if r.store != nil {
		at, mt, err := r.store.GetBalance(context.Background(), teamID)
		if err != nil {
			return Balance{}
		}
		return Balance{AT: at, MT: mt}
	}

	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.balances[teamID]
}

// Credit adds to a team's balance and records an entry.
func (r *Registry) Credit(teamID string, token Token, amount int, reason, ref string) (Entry, error) {
	return r.applyDelta(teamID, token, amount, reason, ref)
}

// Debit subtracts from a team's balance if sufficient funds exist.
func (r *Registry) Debit(teamID string, token Token, amount int, reason, ref string) (Entry, error) {
	return r.applyDelta(teamID, token, -amount, reason, ref)
}

// applyDelta changes balance and writes an entry atomically.
func (r *Registry) applyDelta(teamID string, token Token, delta int, reason, ref string) (Entry, error) {
	if r.store != nil {
		r.mu.Lock()
		defer r.mu.Unlock()

		ctx := context.Background()
		at, mt, err := r.store.GetBalance(ctx, teamID)
		if err != nil {
			return Entry{}, err
		}

		bal := Balance{AT: at, MT: mt}

		switch token {
		case TokenAT:
			if bal.AT+delta < 0 {
				return Entry{}, ErrInsufficientBalance
			}
			bal.AT += delta
		case TokenMT:
			if bal.MT+delta < 0 {
				return Entry{}, ErrInsufficientBalance
			}
			bal.MT += delta
		default:
			return Entry{}, ErrUnknownToken
		}

		entry := Entry{
			ID:        randomID(),
			TeamID:    teamID,
			Token:     token,
			Delta:     delta,
			Balance:   bal,
			Reason:    reason,
			Ref:       ref,
			CreatedAt: time.Now(),
		}

		if err := r.store.Append(ctx, toStorageEntry(entry)); err != nil {
			return Entry{}, err
		}
		return entry, nil
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	bal := r.balances[teamID]

	switch token {
	case TokenAT:
		if bal.AT+delta < 0 {
			return Entry{}, ErrInsufficientBalance
		}
		bal.AT += delta
	case TokenMT:
		if bal.MT+delta < 0 {
			return Entry{}, ErrInsufficientBalance
		}
		bal.MT += delta
	default:
		return Entry{}, ErrUnknownToken
	}

	entry := Entry{
		ID:        randomID(),
		TeamID:    teamID,
		Token:     token,
		Delta:     delta,
		Balance:   bal,
		Reason:    reason,
		Ref:       ref,
		CreatedAt: time.Now(),
	}

	r.entries = append(r.entries, entry)
	r.balances[teamID] = bal

	if err := r.saveUnlocked(); err != nil {
		return Entry{}, err
	}

	return entry, nil
}

// EntriesForTeam returns the most recent N entries for a team (newest last).
func (r *Registry) EntriesForTeam(teamID string, limit int) []Entry {
	if r.store != nil {
		list, err := r.store.ListByTeam(context.Background(), teamID, limit)
		if err != nil {
			return []Entry{}
		}
		entries := make([]Entry, 0, len(list))
		for i := len(list) - 1; i >= 0; i-- {
			entries = append(entries, fromStorageEntry(list[i]))
		}
		return entries
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	var filtered []Entry
	for _, e := range r.entries {
		if e.TeamID == teamID {
			filtered = append(filtered, e)
		}
	}

	if limit <= 0 || len(filtered) <= limit {
		return filtered
	}

	return filtered[len(filtered)-limit:]
}

// ExportAll returns a copy of the full ledger (for admin audit/export).
func (r *Registry) ExportAll() []Entry {
	if r.store != nil {
		list, err := r.store.ExportAll(context.Background())
		if err != nil {
			return []Entry{}
		}
		entries := make([]Entry, 0, len(list))
		for _, e := range list {
			entries = append(entries, fromStorageEntry(e))
		}
		return entries
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	entries := make([]Entry, len(r.entries))
	copy(entries, r.entries)
	return entries
}

// Count returns the total number of entries recorded.
func (r *Registry) Count() int {
	if r.store != nil {
		list, err := r.store.ExportAll(context.Background())
		if err != nil {
			return 0
		}
		return len(list)
	}

	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.entries)
}

// toStorageEntry converts a domain ledger entry to a storage entry.
func toStorageEntry(e Entry) *storage.LedgerEntry {
	return &storage.LedgerEntry{
		ID:        e.ID,
		TeamID:    e.TeamID,
		Token:     string(e.Token),
		Delta:     e.Delta,
		BalanceAT: e.Balance.AT,
		BalanceMT: e.Balance.MT,
		Reason:    e.Reason,
		Ref:       e.Ref,
		CreatedAt: e.CreatedAt,
	}
}

// fromStorageEntry converts a storage entry to a domain ledger entry.
func fromStorageEntry(e *storage.LedgerEntry) Entry {
	return Entry{
		ID:        e.ID,
		TeamID:    e.TeamID,
		Token:     Token(e.Token),
		Delta:     e.Delta,
		Balance:   Balance{AT: e.BalanceAT, MT: e.BalanceMT},
		Reason:    e.Reason,
		Ref:       e.Ref,
		CreatedAt: e.CreatedAt,
	}
}

func randomID() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}
