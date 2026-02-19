package storage

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

var (
	ErrNotFound            = errors.New("not found")
	ErrConflict            = errors.New("already exists")
	ErrInsufficientBalance = errors.New("insufficient balance")
	ErrUnknownToken        = errors.New("unknown token")
)

// PgStore implements Store using PostgreSQL.
type PgStore struct {
	db       *sql.DB
	teams    *pgTeamRepo
	wallets  *pgWalletRepo
	sessions *pgSessionRepo
	ledger   *pgLedgerRepo
	bounties *pgBountyRepo
	duels    *pgDuelRepo
	outcomes *pgOutcomeRepo
	actions  *pgActionRepo
	board    *pgLeaderboardRepo
}

// NewPgStore creates a new PostgreSQL-backed store.
func NewPgStore(dbURL string) (*PgStore, error) {
	db, err := sql.Open("pgx", dbURL)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetMaxIdleConns(5)
	db.SetMaxOpenConns(10)

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	s := &PgStore{db: db}
	s.teams = &pgTeamRepo{db: db}
	s.wallets = &pgWalletRepo{db: db}
	s.sessions = &pgSessionRepo{db: db}
	s.ledger = &pgLedgerRepo{db: db}
	s.bounties = &pgBountyRepo{db: db}
	s.duels = &pgDuelRepo{db: db}
	s.outcomes = &pgOutcomeRepo{db: db}
	s.actions = &pgActionRepo{db: db}
	s.board = &pgLeaderboardRepo{db: db}

	return s, nil
}

func (s *PgStore) Teams() TeamRepository                       { return s.teams }
func (s *PgStore) Wallets() WalletRepository                   { return s.wallets }
func (s *PgStore) Sessions() SessionRepository                 { return s.sessions }
func (s *PgStore) Ledger() LedgerRepository                    { return s.ledger }
func (s *PgStore) Bounties() BountyRepository                  { return s.bounties }
func (s *PgStore) Duels() DuelRepository                       { return s.duels }
func (s *PgStore) ProtocolOutcomes() ProtocolOutcomeRepository { return s.outcomes }
func (s *PgStore) ProtocolActions() ProtocolActionRepository   { return s.actions }
func (s *PgStore) Leaderboard() LeaderboardRepository          { return s.board }
func (s *PgStore) Close() error                                { return s.db.Close() }

// Exec executes a raw query (maintenance use only).
func (s *PgStore) Exec(ctx context.Context, query string, args ...interface{}) (sql.Result, error) {
	return s.db.ExecContext(ctx, query, args...)
}

func fingerprintKey(key string) string {
	sum := sha256.Sum256([]byte(key))
	return fmt.Sprintf("%x", sum[:])
}

// --- Team Repository ---

type pgTeamRepo struct {
	db *sql.DB
}

func (r *pgTeamRepo) Create(ctx context.Context, team *Team) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx,
		`INSERT INTO teams (id, name, email, status, login_token, created_at) VALUES ($1, $2, $3, $4, $5, $6)`,
		team.ID, team.Name, team.Email, team.Status, team.LoginToken, team.CreatedAt)
	if err != nil {
		return fmt.Errorf("insert team: %w", err)
	}

	for _, key := range team.SSHPublicKeys {
		fingerprint := fingerprintKey(key)
		_, err = tx.ExecContext(ctx,
			`INSERT INTO team_ssh_keys (team_id, public_key, fingerprint) VALUES ($1, $2, $3)`,
			team.ID, key, fingerprint)
		if err != nil {
			return fmt.Errorf("insert ssh key: %w", err)
		}
	}

	return tx.Commit()
}

func (r *pgTeamRepo) GetByID(ctx context.Context, id string) (*Team, error) {
	team := &Team{}
	err := r.db.QueryRowContext(ctx,
		`SELECT id, name, email, status, login_token, created_at FROM teams WHERE id = $1`, id).
		Scan(&team.ID, &team.Name, &team.Email, &team.Status, &team.LoginToken, &team.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	rows, err := r.db.QueryContext(ctx,
		`SELECT public_key FROM team_ssh_keys WHERE team_id = $1`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var key string
		if err := rows.Scan(&key); err != nil {
			return nil, err
		}
		team.SSHPublicKeys = append(team.SSHPublicKeys, key)
	}

	return team, rows.Err()
}

func (r *pgTeamRepo) GetBySSHKeyFingerprint(ctx context.Context, fingerprint string) (*Team, error) {
	var teamID string
	err := r.db.QueryRowContext(ctx,
		`SELECT team_id FROM team_ssh_keys WHERE fingerprint = $1`, fingerprint).
		Scan(&teamID)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	return r.GetByID(ctx, teamID)
}

func (r *pgTeamRepo) AddSSHKey(ctx context.Context, teamID, publicKey, fingerprint string) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO team_ssh_keys (team_id, public_key, fingerprint) VALUES ($1, $2, $3)`,
		teamID, publicKey, fingerprintKey(publicKey))
	return err
}

func (r *pgTeamRepo) List(ctx context.Context) ([]*Team, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, name, email, status, login_token, created_at FROM teams ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var teams []*Team
	for rows.Next() {
		team := &Team{}
		if err := rows.Scan(&team.ID, &team.Name, &team.Email, &team.Status, &team.LoginToken, &team.CreatedAt); err != nil {
			return nil, err
		}
		teams = append(teams, team)
	}

	return teams, rows.Err()
}

func (r *pgTeamRepo) UpdateStatus(ctx context.Context, id, status string) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE teams SET status = $1 WHERE id = $2`, status, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *pgTeamRepo) UpdateName(ctx context.Context, id, name string) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE teams SET name = $1 WHERE id = $2`, name, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *pgTeamRepo) NameExists(ctx context.Context, name string) (bool, error) {
	var count int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM teams WHERE name = $1`, name).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// --- Wallet Repository ---

type pgWalletRepo struct {
	db *sql.DB
}

func (r *pgWalletRepo) Bind(ctx context.Context, b *WalletBinding) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO wallet_bindings (team_id, wallet, status, method, reference, bound_at, verified_at, verified_by)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		 ON CONFLICT (team_id) DO UPDATE SET
		   wallet = EXCLUDED.wallet,
		   status = EXCLUDED.status,
		   method = EXCLUDED.method,
		   reference = EXCLUDED.reference,
		   bound_at = EXCLUDED.bound_at`,
		b.TeamID, b.Wallet, b.Status, b.Method, b.Reference, b.BoundAt, b.VerifiedAt, b.VerifiedBy)
	return err
}

func (r *pgWalletRepo) GetByTeamID(ctx context.Context, teamID string) (*WalletBinding, error) {
	b := &WalletBinding{}
	err := r.db.QueryRowContext(ctx,
		`SELECT team_id, wallet, status, method, reference, bound_at, verified_at, verified_by
		 FROM wallet_bindings WHERE team_id = $1`, teamID).
		Scan(&b.TeamID, &b.Wallet, &b.Status, &b.Method, &b.Reference, &b.BoundAt, &b.VerifiedAt, &b.VerifiedBy)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	return b, err
}

func (r *pgWalletRepo) GetByWallet(ctx context.Context, wallet string) (*WalletBinding, error) {
	b := &WalletBinding{}
	err := r.db.QueryRowContext(ctx,
		`SELECT team_id, wallet, status, method, reference, bound_at, verified_at, verified_by
		 FROM wallet_bindings WHERE wallet = $1`, wallet).
		Scan(&b.TeamID, &b.Wallet, &b.Status, &b.Method, &b.Reference, &b.BoundAt, &b.VerifiedAt, &b.VerifiedBy)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	return b, err
}

func (r *pgWalletRepo) MarkPending(ctx context.Context, teamID, method, ref string) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE wallet_bindings SET status = 'pending', method = $1, reference = $2 WHERE team_id = $3`,
		method, ref, teamID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *pgWalletRepo) Verify(ctx context.Context, teamID, verifiedBy string) error {
	now := time.Now()
	res, err := r.db.ExecContext(ctx,
		`UPDATE wallet_bindings SET status = 'verified', verified_at = $1, verified_by = $2 WHERE team_id = $3`,
		now, verifiedBy, teamID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *pgWalletRepo) ListPending(ctx context.Context) ([]*WalletBinding, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT team_id, wallet, status, method, reference, bound_at, verified_at, verified_by
		 FROM wallet_bindings WHERE status IN ('unpaid', 'pending') ORDER BY bound_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bindings []*WalletBinding
	for rows.Next() {
		b := &WalletBinding{}
		if err := rows.Scan(&b.TeamID, &b.Wallet, &b.Status, &b.Method, &b.Reference, &b.BoundAt, &b.VerifiedAt, &b.VerifiedBy); err != nil {
			return nil, err
		}
		bindings = append(bindings, b)
	}
	return bindings, rows.Err()
}

func (r *pgWalletRepo) ListAll(ctx context.Context) ([]*WalletBinding, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT team_id, wallet, status, method, reference, bound_at, verified_at, verified_by
		 FROM wallet_bindings ORDER BY bound_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bindings []*WalletBinding
	for rows.Next() {
		b := &WalletBinding{}
		if err := rows.Scan(&b.TeamID, &b.Wallet, &b.Status, &b.Method, &b.Reference, &b.BoundAt, &b.VerifiedAt, &b.VerifiedBy); err != nil {
			return nil, err
		}
		bindings = append(bindings, b)
	}
	return bindings, rows.Err()
}

func (r *pgWalletRepo) LogOperation(ctx context.Context, op *WalletOperation) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO wallet_operations (id, team_id, operation, wallet_address, status, message, ip_address, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		op.ID, op.TeamID, op.Operation, op.WalletAddress, op.Status, op.Message, op.IPAddress, op.CreatedAt)
	return err
}

func (r *pgWalletRepo) GetOperations(ctx context.Context, teamID string, limit int) ([]*WalletOperation, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, team_id, operation, wallet_address, status, message, ip_address, created_at
		 FROM wallet_operations WHERE team_id = $1 ORDER BY created_at DESC LIMIT $2`,
		teamID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ops []*WalletOperation
	for rows.Next() {
		op := &WalletOperation{}
		if err := rows.Scan(&op.ID, &op.TeamID, &op.Operation, &op.WalletAddress, &op.Status, &op.Message, &op.IPAddress, &op.CreatedAt); err != nil {
			return nil, err
		}
		ops = append(ops, op)
	}
	return ops, rows.Err()
}

// --- Session Repository ---

type pgSessionRepo struct {
	db *sql.DB
}

func (r *pgSessionRepo) Create(ctx context.Context, s *Session) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO sessions (id, team_id, token, ip, created_at, last_activity, expires_at, status)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		s.ID, s.TeamID, s.Token, s.IP, s.CreatedAt, s.LastActivity, s.ExpiresAt, s.Status)
	return err
}

func (r *pgSessionRepo) GetByID(ctx context.Context, id string) (*Session, error) {
	s := &Session{}
	err := r.db.QueryRowContext(ctx,
		`SELECT id, team_id, token, ip, created_at, last_activity, expires_at, status
		 FROM sessions WHERE id = $1`, id).
		Scan(&s.ID, &s.TeamID, &s.Token, &s.IP, &s.CreatedAt, &s.LastActivity, &s.ExpiresAt, &s.Status)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	return s, err
}

func (r *pgSessionRepo) GetByToken(ctx context.Context, token string) (*Session, error) {
	s := &Session{}
	err := r.db.QueryRowContext(ctx,
		`SELECT id, team_id, token, ip, created_at, last_activity, expires_at, status
		 FROM sessions WHERE token = $1`, token).
		Scan(&s.ID, &s.TeamID, &s.Token, &s.IP, &s.CreatedAt, &s.LastActivity, &s.ExpiresAt, &s.Status)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	return s, err
}

func (r *pgSessionRepo) UpdateActivity(ctx context.Context, id string, lastActivity, expiresAt time.Time) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE sessions SET last_activity = $1, expires_at = $2 WHERE id = $3`,
		lastActivity, expiresAt, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *pgSessionRepo) UpdateStatus(ctx context.Context, id, status string) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE sessions SET status = $1 WHERE id = $2`, status, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *pgSessionRepo) ListByTeam(ctx context.Context, teamID string) ([]*Session, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, team_id, token, ip, created_at, last_activity, expires_at, status
		 FROM sessions WHERE team_id = $1 ORDER BY created_at DESC`, teamID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sessions []*Session
	for rows.Next() {
		s := &Session{}
		if err := rows.Scan(&s.ID, &s.TeamID, &s.Token, &s.IP, &s.CreatedAt, &s.LastActivity, &s.ExpiresAt, &s.Status); err != nil {
			return nil, err
		}
		sessions = append(sessions, s)
	}
	return sessions, rows.Err()
}

func (r *pgSessionRepo) DeleteExpired(ctx context.Context) (int, error) {
	res, err := r.db.ExecContext(ctx,
		`DELETE FROM sessions WHERE expires_at < NOW() OR status != 'active'`)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return int(n), nil
}

// --- Ledger Repository ---

type pgLedgerRepo struct {
	db *sql.DB
}

func (r *pgLedgerRepo) Append(ctx context.Context, e *LedgerEntry) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO ledger (id, team_id, token, delta, balance_at, balance_mt, reason, ref, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		e.ID, e.TeamID, e.Token, e.Delta, e.BalanceAT, e.BalanceMT, e.Reason, e.Ref, e.CreatedAt)
	return err
}

// AppendWithBalance applies a delta with a row-level lock to prevent overdrafts.
func (r *pgLedgerRepo) AppendWithBalance(ctx context.Context, e *LedgerEntry) (*LedgerEntry, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()

	var balanceAT, balanceMT int
	err = tx.QueryRowContext(ctx,
		`SELECT COALESCE(balance_at, 0), COALESCE(balance_mt, 0)
		 FROM ledger WHERE team_id = $1
		 ORDER BY created_at DESC
		 LIMIT 1
		 FOR UPDATE`, e.TeamID).Scan(&balanceAT, &balanceMT)
	if err == sql.ErrNoRows {
		err = nil
		balanceAT, balanceMT = 0, 0
	}
	if err != nil {
		return nil, err
	}

	token := strings.ToUpper(e.Token)
	newEntry := *e
	switch token {
	case "AT":
		if balanceAT+e.Delta < 0 {
			return nil, ErrInsufficientBalance
		}
		newEntry.BalanceAT = balanceAT + e.Delta
		newEntry.BalanceMT = balanceMT
	case "MT":
		if balanceMT+e.Delta < 0 {
			return nil, ErrInsufficientBalance
		}
		newEntry.BalanceAT = balanceAT
		newEntry.BalanceMT = balanceMT + e.Delta
	default:
		return nil, ErrUnknownToken
	}

	_, err = tx.ExecContext(ctx,
		`INSERT INTO ledger (id, team_id, token, delta, balance_at, balance_mt, reason, ref, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		newEntry.ID, newEntry.TeamID, token, newEntry.Delta, newEntry.BalanceAT, newEntry.BalanceMT, newEntry.Reason, newEntry.Ref, newEntry.CreatedAt)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	committed = true
	return &newEntry, nil
}

func (r *pgLedgerRepo) GetBalance(ctx context.Context, teamID string) (at, mt int, err error) {
	err = r.db.QueryRowContext(ctx,
		`SELECT COALESCE(balance_at, 0), COALESCE(balance_mt, 0)
		 FROM ledger WHERE team_id = $1 ORDER BY created_at DESC LIMIT 1`, teamID).
		Scan(&at, &mt)
	if err == sql.ErrNoRows {
		return 0, 0, nil
	}
	return at, mt, err
}

func (r *pgLedgerRepo) ListByTeam(ctx context.Context, teamID string, limit int) ([]*LedgerEntry, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, team_id, token, delta, balance_at, balance_mt, reason, ref, created_at
		 FROM ledger WHERE team_id = $1 ORDER BY created_at DESC LIMIT $2`, teamID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []*LedgerEntry
	for rows.Next() {
		e := &LedgerEntry{}
		if err := rows.Scan(&e.ID, &e.TeamID, &e.Token, &e.Delta, &e.BalanceAT, &e.BalanceMT, &e.Reason, &e.Ref, &e.CreatedAt); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

func (r *pgLedgerRepo) ExportAll(ctx context.Context) ([]*LedgerEntry, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, team_id, token, delta, balance_at, balance_mt, reason, ref, created_at
		 FROM ledger ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []*LedgerEntry
	for rows.Next() {
		e := &LedgerEntry{}
		if err := rows.Scan(&e.ID, &e.TeamID, &e.Token, &e.Delta, &e.BalanceAT, &e.BalanceMT, &e.Reason, &e.Ref, &e.CreatedAt); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

// --- Bounty Repository ---

type pgBountyRepo struct {
	db *sql.DB
}

func (r *pgBountyRepo) Create(ctx context.Context, b *Bounty) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO bounties (id, title, reward_mt, metric, status, created_at, closes_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		b.ID, b.Title, b.RewardMT, b.Metric, b.Status, b.CreatedAt, b.ClosesAt)
	return err
}

func (r *pgBountyRepo) GetByID(ctx context.Context, id string) (*Bounty, error) {
	b := &Bounty{}
	err := r.db.QueryRowContext(ctx,
		`SELECT id, title, reward_mt, metric, status, created_at, closes_at
		 FROM bounties WHERE id = $1`, id).
		Scan(&b.ID, &b.Title, &b.RewardMT, &b.Metric, &b.Status, &b.CreatedAt, &b.ClosesAt)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	return b, err
}

func (r *pgBountyRepo) ListOpen(ctx context.Context) ([]*Bounty, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, title, reward_mt, metric, status, created_at, closes_at
		 FROM bounties WHERE status = 'open' ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bounties []*Bounty
	for rows.Next() {
		b := &Bounty{}
		if err := rows.Scan(&b.ID, &b.Title, &b.RewardMT, &b.Metric, &b.Status, &b.CreatedAt, &b.ClosesAt); err != nil {
			return nil, err
		}
		bounties = append(bounties, b)
	}
	return bounties, rows.Err()
}

func (r *pgBountyRepo) Close(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE bounties SET status = 'closed' WHERE id = $1`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *pgBountyRepo) Submit(ctx context.Context, sub *BountySubmission) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO bounty_submissions (id, bounty_id, team_id, score, payload, verified, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)
		 ON CONFLICT (bounty_id, team_id) DO UPDATE SET
		   score = CASE WHEN EXCLUDED.score > bounty_submissions.score THEN EXCLUDED.score ELSE bounty_submissions.score END,
		   payload = CASE WHEN EXCLUDED.score > bounty_submissions.score THEN EXCLUDED.payload ELSE bounty_submissions.payload END,
		   verified = CASE WHEN EXCLUDED.score > bounty_submissions.score THEN EXCLUDED.verified ELSE bounty_submissions.verified END`,
		sub.ID, sub.BountyID, sub.TeamID, sub.Score, sub.Payload, sub.Verified, sub.CreatedAt)
	return err
}

func (r *pgBountyRepo) GetSubmission(ctx context.Context, bountyID, teamID string) (*BountySubmission, error) {
	sub := &BountySubmission{}
	err := r.db.QueryRowContext(ctx,
		`SELECT id, bounty_id, team_id, score, payload, verified, created_at
		 FROM bounty_submissions WHERE bounty_id = $1 AND team_id = $2`, bountyID, teamID).
		Scan(&sub.ID, &sub.BountyID, &sub.TeamID, &sub.Score, &sub.Payload, &sub.Verified, &sub.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	return sub, err
}

func (r *pgBountyRepo) ListSubmissions(ctx context.Context, teamID string, limit int) ([]*BountySubmission, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, bounty_id, team_id, score, payload, verified, created_at
		 FROM bounty_submissions WHERE team_id = $1 ORDER BY created_at DESC LIMIT $2`, teamID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subs []*BountySubmission
	for rows.Next() {
		sub := &BountySubmission{}
		if err := rows.Scan(&sub.ID, &sub.BountyID, &sub.TeamID, &sub.Score, &sub.Payload, &sub.Verified, &sub.CreatedAt); err != nil {
			return nil, err
		}
		subs = append(subs, sub)
	}
	return subs, rows.Err()
}

// --- Duel Repository ---

type pgDuelRepo struct {
	db *sql.DB
}

func (r *pgDuelRepo) Enqueue(ctx context.Context, teamID string, entryMT int) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO duel_queue (team_id, entry_mt) VALUES ($1, $2)`, teamID, entryMT)
	return err
}

func (r *pgDuelRepo) CountByTeam(ctx context.Context, teamID string) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM duel_queue WHERE team_id = $1`, teamID).Scan(&count)
	return count, err
}

func (r *pgDuelRepo) PopPair(ctx context.Context) (*DuelQueueEntry, *DuelQueueEntry, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback()

	rows, err := tx.QueryContext(ctx,
		`SELECT id, team_id, entry_mt, queued_at FROM duel_queue ORDER BY queued_at LIMIT 2 FOR UPDATE`)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	var entries []*DuelQueueEntry
	for rows.Next() {
		e := &DuelQueueEntry{}
		if err := rows.Scan(&e.ID, &e.TeamID, &e.EntryMT, &e.QueuedAt); err != nil {
			return nil, nil, err
		}
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	if len(entries) < 2 {
		return nil, nil, nil
	}

	_, err = tx.ExecContext(ctx,
		`DELETE FROM duel_queue WHERE id IN ($1, $2)`, entries[0].ID, entries[1].ID)
	if err != nil {
		return nil, nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, nil, err
	}

	return entries[0], entries[1], nil
}

func (r *pgDuelRepo) WaitingCount(ctx context.Context) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM duel_queue`).Scan(&count)
	return count, err
}

func (r *pgDuelRepo) CreateMatch(ctx context.Context, m *DuelMatch) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO duel_matches (id, team_a, team_b, entry_mt, winner, status, created_at, settled_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		m.ID, m.TeamA, m.TeamB, m.EntryMT, m.Winner, m.Status, m.CreatedAt, m.SettledAt)
	return err
}

func (r *pgDuelRepo) SettleMatch(ctx context.Context, matchID, winner string) error {
	now := time.Now()
	res, err := r.db.ExecContext(ctx,
		`UPDATE duel_matches SET status = 'settled', winner = $1, settled_at = $2 WHERE id = $3`,
		winner, now, matchID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// --- Protocol Outcome Repository ---

type pgOutcomeRepo struct {
	db *sql.DB
}

func (r *pgOutcomeRepo) Record(ctx context.Context, o *ProtocolOutcome) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO protocol_outcomes (epoch, name, value, pool, share, actions, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)
		 ON CONFLICT (epoch, name) DO UPDATE SET
		   value = EXCLUDED.value, pool = EXCLUDED.pool, share = EXCLUDED.share, actions = EXCLUDED.actions`,
		o.Epoch, o.Name, o.Value, o.Pool, o.Share, o.Actions, o.CreatedAt)
	return err
}

func (r *pgOutcomeRepo) GetByEpoch(ctx context.Context, epoch int) ([]*ProtocolOutcome, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, epoch, name, value, pool, share, actions, created_at
		 FROM protocol_outcomes WHERE epoch = $1 ORDER BY name`, epoch)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var outcomes []*ProtocolOutcome
	for rows.Next() {
		o := &ProtocolOutcome{}
		if err := rows.Scan(&o.ID, &o.Epoch, &o.Name, &o.Value, &o.Pool, &o.Share, &o.Actions, &o.CreatedAt); err != nil {
			return nil, err
		}
		outcomes = append(outcomes, o)
	}
	return outcomes, rows.Err()
}

func (r *pgOutcomeRepo) GetLatestEpoch(ctx context.Context) (int, error) {
	var epoch int
	err := r.db.QueryRowContext(ctx,
		`SELECT COALESCE(MAX(epoch), 0) FROM protocol_outcomes`).Scan(&epoch)
	return epoch, err
}

// --- Protocol Action Repository ---

type pgActionRepo struct {
	db *sql.DB
}

func (r *pgActionRepo) Append(ctx context.Context, a *ProtocolAction) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO protocol_actions (epoch, team_id, protocol, kind, amount, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		a.Epoch, a.TeamID, a.Protocol, a.Kind, a.Amount, a.CreatedAt)
	return err
}

func (r *pgActionRepo) ListByEpoch(ctx context.Context, epoch int, limit int) ([]*ProtocolAction, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, epoch, team_id, protocol, kind, amount, created_at
		 FROM protocol_actions
		 WHERE epoch = $1
		 ORDER BY created_at DESC
		 LIMIT $2`, epoch, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var acts []*ProtocolAction
	for rows.Next() {
		a := &ProtocolAction{}
		if err := rows.Scan(&a.ID, &a.Epoch, &a.TeamID, &a.Protocol, &a.Kind, &a.Amount, &a.CreatedAt); err != nil {
			return nil, err
		}
		acts = append(acts, a)
	}
	return acts, rows.Err()
}

// --- Leaderboard Repository ---

// --- Leaderboard Repository ---

type pgLeaderboardRepo struct {
	db *sql.DB
}

func (r *pgLeaderboardRepo) Append(ctx context.Context, row *LeaderboardRow) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO leaderboard (team_id, team_name, combined_score, forecast_score, game_score, cost, risk, rank, epoch, created_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
		row.TeamID, row.TeamName, row.CombinedScore, row.ForecastScore, row.GameScore, row.Cost, row.Risk, row.Rank, row.Epoch, row.CreatedAt)
	return err
}

func (r *pgLeaderboardRepo) Top(ctx context.Context, limit int) ([]*LeaderboardRow, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT team_id, team_name, combined_score, forecast_score, game_score, cost, risk, rank, epoch, created_at
		 FROM leaderboard
		 ORDER BY epoch DESC, rank ASC
		 LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*LeaderboardRow
	for rows.Next() {
		rw := &LeaderboardRow{}
		if err := rows.Scan(&rw.TeamID, &rw.TeamName, &rw.CombinedScore, &rw.ForecastScore, &rw.GameScore, &rw.Cost, &rw.Risk, &rw.Rank, &rw.Epoch, &rw.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, rw)
	}
	return out, rows.Err()
}

func (r *pgLeaderboardRepo) LatestByTeam(ctx context.Context, teamID string, limit int) ([]*LeaderboardRow, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT team_id, team_name, combined_score, forecast_score, game_score, cost, risk, rank, epoch, created_at
		 FROM leaderboard
		 WHERE team_id = $1
		 ORDER BY epoch DESC
		 LIMIT $2`, teamID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*LeaderboardRow
	for rows.Next() {
		rw := &LeaderboardRow{}
		if err := rows.Scan(&rw.TeamID, &rw.TeamName, &rw.CombinedScore, &rw.ForecastScore, &rw.GameScore, &rw.Cost, &rw.Risk, &rw.Rank, &rw.Epoch, &rw.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, rw)
	}
	return out, rows.Err()
}
