-- LuckHack PostgreSQL Schema
-- Run with: psql $DATABASE_URL -f schema.sql

-- Teams table
CREATE TABLE IF NOT EXISTS teams (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    email TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'active',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_teams_status ON teams(status);
CREATE INDEX IF NOT EXISTS idx_teams_email ON teams(email);

-- SSH keys for teams (separate table for multiple keys per team)
CREATE TABLE IF NOT EXISTS team_ssh_keys (
    id SERIAL PRIMARY KEY,
    team_id TEXT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    public_key TEXT NOT NULL,
    fingerprint TEXT NOT NULL UNIQUE,
    added_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_team_ssh_keys_team_id ON team_ssh_keys(team_id);
CREATE INDEX IF NOT EXISTS idx_team_ssh_keys_fingerprint ON team_ssh_keys(fingerprint);

-- Wallet bindings
CREATE TABLE IF NOT EXISTS wallet_bindings (
    team_id TEXT PRIMARY KEY REFERENCES teams(id) ON DELETE CASCADE,
    wallet TEXT NOT NULL UNIQUE,
    status TEXT NOT NULL DEFAULT 'unpaid',
    method TEXT,
    reference TEXT,
    bound_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    verified_at TIMESTAMPTZ,
    verified_by TEXT
);

CREATE INDEX IF NOT EXISTS idx_wallet_bindings_wallet ON wallet_bindings(wallet);
CREATE INDEX IF NOT EXISTS idx_wallet_bindings_status ON wallet_bindings(status);

-- Sessions
CREATE TABLE IF NOT EXISTS sessions (
    id TEXT PRIMARY KEY,
    team_id TEXT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    token TEXT NOT NULL UNIQUE,
    ip TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_activity TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ NOT NULL,
    status TEXT NOT NULL DEFAULT 'active'
);

CREATE INDEX IF NOT EXISTS idx_sessions_team_id ON sessions(team_id);
CREATE INDEX IF NOT EXISTS idx_sessions_token ON sessions(token);
CREATE INDEX IF NOT EXISTS idx_sessions_expires_at ON sessions(expires_at);
CREATE INDEX IF NOT EXISTS idx_sessions_status ON sessions(status);

-- Ledger (append-only token balance changes)
CREATE TABLE IF NOT EXISTS ledger (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    team_id TEXT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    token TEXT NOT NULL CHECK (token IN ('AT', 'MT')),
    delta INT NOT NULL,
    balance_at INT NOT NULL,
    balance_mt INT NOT NULL,
    reason TEXT NOT NULL,
    ref TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_ledger_team_id ON ledger(team_id);
CREATE INDEX IF NOT EXISTS idx_ledger_token ON ledger(token);
CREATE INDEX IF NOT EXISTS idx_ledger_created_at ON ledger(created_at);

-- Bounties
CREATE TABLE IF NOT EXISTS bounties (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    reward_mt INT NOT NULL,
    metric TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'open',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    closes_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_bounties_status ON bounties(status);

-- Bounty submissions
CREATE TABLE IF NOT EXISTS bounty_submissions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    bounty_id TEXT NOT NULL REFERENCES bounties(id) ON DELETE CASCADE,
    team_id TEXT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    score NUMERIC NOT NULL,
    payload JSONB,
    verified BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(bounty_id, team_id)
);

CREATE INDEX IF NOT EXISTS idx_bounty_submissions_bounty_id ON bounty_submissions(bounty_id);
CREATE INDEX IF NOT EXISTS idx_bounty_submissions_team_id ON bounty_submissions(team_id);

-- Duel queue
CREATE TABLE IF NOT EXISTS duel_queue (
    id SERIAL PRIMARY KEY,
    team_id TEXT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    entry_mt INT NOT NULL,
    queued_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_duel_queue_team_id ON duel_queue(team_id);
CREATE INDEX IF NOT EXISTS idx_duel_queue_queued_at ON duel_queue(queued_at);

-- Duel matches (settled duels)
CREATE TABLE IF NOT EXISTS duel_matches (
    id TEXT PRIMARY KEY,
    team_a TEXT NOT NULL REFERENCES teams(id),
    team_b TEXT NOT NULL REFERENCES teams(id),
    entry_mt INT NOT NULL,
    winner TEXT REFERENCES teams(id),
    status TEXT NOT NULL DEFAULT 'active',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    settled_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_duel_matches_status ON duel_matches(status);

-- Protocol outcomes (per-epoch scoring results)
CREATE TABLE IF NOT EXISTS protocol_outcomes (
    id SERIAL PRIMARY KEY,
    epoch INT NOT NULL,
    name TEXT NOT NULL,
    value NUMERIC NOT NULL,
    pool INT NOT NULL,
    share NUMERIC NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(epoch, name)
);

CREATE INDEX IF NOT EXISTS idx_protocol_outcomes_epoch ON protocol_outcomes(epoch);

-- Wallet operations audit log
CREATE TABLE IF NOT EXISTS wallet_operations (
    id TEXT PRIMARY KEY,
    team_id TEXT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    operation TEXT NOT NULL,
    wallet_address TEXT,
    status TEXT NOT NULL,
    message TEXT,
    ip_address TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_wallet_operations_team_id ON wallet_operations(team_id);
CREATE INDEX IF NOT EXISTS idx_wallet_operations_created_at ON wallet_operations(created_at);

-- Migrations
ALTER TABLE teams ADD COLUMN IF NOT EXISTS login_token TEXT;

-- Seed Demo User
INSERT INTO teams (id, name, email, login_token, status)
VALUES ('play', 'Demo Player', 'demo@luckhack.ch', 'luckhack', 'active')
ON CONFLICT (id) DO UPDATE SET login_token = 'luckhack', status = 'active';
