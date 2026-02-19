package storage

import (
	"context"
	"time"
)

// Team represents a registered team.
type Team struct {
	ID            string
	Name          string
	Email         string
	SSHPublicKeys []string
	LoginToken    string
	CreatedAt     time.Time
	Status        string
}

// WalletBinding represents a team's wallet and payment status.
type WalletBinding struct {
	TeamID     string
	Wallet     string
	Status     string
	Method     string
	Reference  string
	BoundAt    time.Time
	VerifiedAt *time.Time
	VerifiedBy string
}

// Session represents an active SSH session.
type Session struct {
	ID           string
	TeamID       string
	Token        string
	IP           string
	CreatedAt    time.Time
	LastActivity time.Time
	ExpiresAt    time.Time
	Status       string
}

// LedgerEntry represents a token balance change.
type LedgerEntry struct {
	ID        string
	TeamID    string
	Token     string
	Delta     int
	BalanceAT int
	BalanceMT int
	Reason    string
	Ref       string
	CreatedAt time.Time
}

// LeaderboardRow represents a scored team entry.
type LeaderboardRow struct {
	TeamID        string
	TeamName      string
	CombinedScore int
	ForecastScore int
	GameScore     int
	Cost          float64
	Risk          float64
	Rank          int
	Epoch         int
	CreatedAt     time.Time
}

// LeaderboardRepository persists scored rows.
type LeaderboardRepository interface {
	Append(ctx context.Context, row *LeaderboardRow) error
	Top(ctx context.Context, limit int) ([]*LeaderboardRow, error)
	LatestByTeam(ctx context.Context, teamID string, limit int) ([]*LeaderboardRow, error)
}

// Bounty describes a task with MT reward.
type Bounty struct {
	ID        string
	Title     string
	RewardMT  int
	Metric    string
	Status    string
	CreatedAt time.Time
	ClosesAt  *time.Time
}

// BountySubmission is a team's attempt at a bounty.
type BountySubmission struct {
	ID        string
	BountyID  string
	TeamID    string
	Score     float64
	Payload   string
	Verified  bool
	CreatedAt time.Time
}

// DuelQueueEntry represents a team waiting for a duel.
type DuelQueueEntry struct {
	ID       int
	TeamID   string
	EntryMT  int
	QueuedAt time.Time
}

// DuelMatch represents a matched duel between two teams.
type DuelMatch struct {
	ID        string
	TeamA     string
	TeamB     string
	EntryMT   int
	Winner    string
	Status    string
	CreatedAt time.Time
	SettledAt *time.Time
}

// ProtocolOutcome stores per-epoch scoring results.
type ProtocolOutcome struct {
	ID        int
	Epoch     int
	Name      string
	Value     float64
	Pool      int
	Share     float64
	Actions   int
	CreatedAt time.Time
}

// ProtocolAction stores a single act command for audit/replay.
type ProtocolAction struct {
	ID        int
	Epoch     int
	TeamID    string
	Protocol  string
	Kind      string
	Amount    int
	CreatedAt time.Time
}

// WalletOperation is an audit log entry.
type WalletOperation struct {
	ID            string
	TeamID        string
	Operation     string
	WalletAddress string
	Status        string
	Message       string
	IPAddress     string
	CreatedAt     time.Time
}

// TeamRepository defines team storage operations.
type TeamRepository interface {
	Create(ctx context.Context, team *Team) error
	GetByID(ctx context.Context, id string) (*Team, error)
	GetBySSHKeyFingerprint(ctx context.Context, fingerprint string) (*Team, error)
	AddSSHKey(ctx context.Context, teamID, publicKey, fingerprint string) error
	List(ctx context.Context) ([]*Team, error)
	UpdateStatus(ctx context.Context, id, status string) error
	UpdateName(ctx context.Context, id, name string) error
	NameExists(ctx context.Context, name string) (bool, error)
}

// WalletRepository defines wallet binding operations.
type WalletRepository interface {
	Bind(ctx context.Context, binding *WalletBinding) error
	GetByTeamID(ctx context.Context, teamID string) (*WalletBinding, error)
	GetByWallet(ctx context.Context, wallet string) (*WalletBinding, error)
	MarkPending(ctx context.Context, teamID, method, ref string) error
	Verify(ctx context.Context, teamID, verifiedBy string) error
	ListPending(ctx context.Context) ([]*WalletBinding, error)
	ListAll(ctx context.Context) ([]*WalletBinding, error)
	LogOperation(ctx context.Context, op *WalletOperation) error
	GetOperations(ctx context.Context, teamID string, limit int) ([]*WalletOperation, error)
}

// SessionRepository defines session storage operations.
type SessionRepository interface {
	Create(ctx context.Context, session *Session) error
	GetByID(ctx context.Context, id string) (*Session, error)
	GetByToken(ctx context.Context, token string) (*Session, error)
	UpdateActivity(ctx context.Context, id string, lastActivity, expiresAt time.Time) error
	UpdateStatus(ctx context.Context, id, status string) error
	ListByTeam(ctx context.Context, teamID string) ([]*Session, error)
	DeleteExpired(ctx context.Context) (int, error)
}

// LedgerRepository defines ledger operations.
type LedgerRepository interface {
	Append(ctx context.Context, entry *LedgerEntry) error
	AppendWithBalance(ctx context.Context, entry *LedgerEntry) (*LedgerEntry, error)
	GetBalance(ctx context.Context, teamID string) (at, mt int, err error)
	ListByTeam(ctx context.Context, teamID string, limit int) ([]*LedgerEntry, error)
	ExportAll(ctx context.Context) ([]*LedgerEntry, error)
}

// BountyRepository defines bounty operations.
type BountyRepository interface {
	Create(ctx context.Context, bounty *Bounty) error
	GetByID(ctx context.Context, id string) (*Bounty, error)
	ListOpen(ctx context.Context) ([]*Bounty, error)
	Close(ctx context.Context, id string) error
	Submit(ctx context.Context, sub *BountySubmission) error
	GetSubmission(ctx context.Context, bountyID, teamID string) (*BountySubmission, error)
	ListSubmissions(ctx context.Context, teamID string, limit int) ([]*BountySubmission, error)
}

// DuelRepository defines duel queue operations.
type DuelRepository interface {
	Enqueue(ctx context.Context, teamID string, entryMT int) error
	CountByTeam(ctx context.Context, teamID string) (int, error)
	PopPair(ctx context.Context) (*DuelQueueEntry, *DuelQueueEntry, error)
	WaitingCount(ctx context.Context) (int, error)
	CreateMatch(ctx context.Context, match *DuelMatch) error
	SettleMatch(ctx context.Context, matchID, winner string) error
}

// ProtocolOutcomeRepository defines protocol outcome operations.
type ProtocolOutcomeRepository interface {
	Record(ctx context.Context, outcome *ProtocolOutcome) error
	GetByEpoch(ctx context.Context, epoch int) ([]*ProtocolOutcome, error)
	GetLatestEpoch(ctx context.Context) (int, error)
}

// ProtocolActionRepository defines action audit operations.
type ProtocolActionRepository interface {
	Append(ctx context.Context, action *ProtocolAction) error
	ListByEpoch(ctx context.Context, epoch int, limit int) ([]*ProtocolAction, error)
}

// Store aggregates all repositories.
type Store interface {
	Teams() TeamRepository
	Wallets() WalletRepository
	Sessions() SessionRepository
	Ledger() LedgerRepository
	Bounties() BountyRepository
	Duels() DuelRepository
	ProtocolOutcomes() ProtocolOutcomeRepository
	ProtocolActions() ProtocolActionRepository
	Leaderboard() LeaderboardRepository
	Close() error
}
