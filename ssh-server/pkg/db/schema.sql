-- LuckHack PostgreSQL schema
-- Safe defaults: no extensions required.

BEGIN;

CREATE TABLE IF NOT EXISTS teams (
    id          TEXT PRIMARY KEY,
    name        TEXT NOT NULL,
    email       TEXT NOT NULL,
    status      TEXT NOT NULL DEFAULT 'active',
    login_token TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS team_ssh_keys (
    team_id     TEXT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    public_key  TEXT NOT NULL,
    fingerprint TEXT NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (team_id, fingerprint)
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_team_ssh_keys_fingerprint ON team_ssh_keys(fingerprint);

CREATE TABLE IF NOT EXISTS wallet_bindings (
    team_id     TEXT PRIMARY KEY REFERENCES teams(id) ON DELETE CASCADE,
    wallet      TEXT NOT NULL,
    status      TEXT NOT NULL,
    method      TEXT,
    reference   TEXT,
    bound_at    TIMESTAMPTZ NOT NULL,
    verified_at TIMESTAMPTZ,
    verified_by TEXT
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_wallet_bindings_wallet ON wallet_bindings(wallet);
CREATE INDEX IF NOT EXISTS idx_wallet_bindings_status ON wallet_bindings(status);

CREATE TABLE IF NOT EXISTS wallet_operations (
    id             TEXT PRIMARY KEY,
    team_id        TEXT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    operation      TEXT NOT NULL,
    wallet_address TEXT,
    status         TEXT,
    message        TEXT,
    ip_address     TEXT,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_wallet_ops_team_created ON wallet_operations(team_id, created_at DESC);

CREATE TABLE IF NOT EXISTS sessions (
    id            TEXT PRIMARY KEY,
    team_id       TEXT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    token         TEXT NOT NULL UNIQUE,
    ip            TEXT,
    created_at    TIMESTAMPTZ NOT NULL,
    last_activity TIMESTAMPTZ NOT NULL,
    expires_at    TIMESTAMPTZ NOT NULL,
    status        TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_sessions_team_created ON sessions(team_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_sessions_expires ON sessions(expires_at);

CREATE TABLE IF NOT EXISTS ledger (
    id         TEXT PRIMARY KEY,
    team_id    TEXT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    token      TEXT NOT NULL,
    delta      INT  NOT NULL,
    balance_at INT  NOT NULL,
    balance_mt INT  NOT NULL,
    reason     TEXT,
    ref        TEXT,
    created_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_ledger_team_created ON ledger(team_id, created_at DESC);

CREATE TABLE IF NOT EXISTS bounties (
    id         TEXT PRIMARY KEY,
    title      TEXT NOT NULL,
    reward_mt  INT  NOT NULL,
    metric     TEXT NOT NULL,
    status     TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    closes_at  TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS bounty_submissions (
    id         TEXT PRIMARY KEY,
    bounty_id  TEXT NOT NULL REFERENCES bounties(id) ON DELETE CASCADE,
    team_id    TEXT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    score      NUMERIC NOT NULL,
    payload    JSONB,
    verified   BOOL NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL,
    UNIQUE (bounty_id, team_id)
);
CREATE INDEX IF NOT EXISTS idx_bounty_submissions_team ON bounty_submissions(team_id, created_at DESC);

CREATE TABLE IF NOT EXISTS duel_queue (
    id        SERIAL PRIMARY KEY,
    team_id   TEXT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    entry_mt  INT NOT NULL,
    queued_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_duel_queue_team ON duel_queue(team_id);

CREATE TABLE IF NOT EXISTS duel_matches (
    id         TEXT PRIMARY KEY,
    team_a     TEXT REFERENCES teams(id) ON DELETE SET NULL,
    team_b     TEXT REFERENCES teams(id) ON DELETE SET NULL,
    entry_mt   INT NOT NULL,
    winner     TEXT,
    status     TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    settled_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_duel_matches_status ON duel_matches(status);

CREATE TABLE IF NOT EXISTS protocol_outcomes (
    id         SERIAL PRIMARY KEY,
    epoch      INT NOT NULL,
    name       TEXT NOT NULL,
    value      NUMERIC NOT NULL,
    pool       INT NOT NULL,
    share      NUMERIC NOT NULL,
    actions    INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (epoch, name)
);

CREATE TABLE IF NOT EXISTS protocol_actions (
    id         SERIAL PRIMARY KEY,
    epoch      INT NOT NULL,
    team_id    TEXT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    protocol   TEXT NOT NULL,
    kind       TEXT NOT NULL,
    amount     INT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_protocol_actions_epoch ON protocol_actions(epoch, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_protocol_actions_team ON protocol_actions(team_id, created_at DESC);

CREATE TABLE IF NOT EXISTS leaderboard (
    id              SERIAL PRIMARY KEY,
    team_id         TEXT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    team_name       TEXT,
    combined_score  INT NOT NULL,
    forecast_score  INT NOT NULL,
    game_score      INT NOT NULL,
    cost            NUMERIC NOT NULL,
    risk            NUMERIC NOT NULL,
    rank            INT NOT NULL,
    epoch           INT NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_leaderboard_epoch_rank ON leaderboard(epoch, rank);
CREATE INDEX IF NOT EXISTS idx_leaderboard_team ON leaderboard(team_id, created_at DESC);

CREATE TABLE IF NOT EXISTS leaderboard (
    id              SERIAL PRIMARY KEY,
    team_id         TEXT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    team_name       TEXT,
    combined_score  INT NOT NULL,
    forecast_score  INT NOT NULL,
    game_score      INT NOT NULL,
    cost            NUMERIC NOT NULL,
    risk            NUMERIC NOT NULL,
    rank            INT NOT NULL,
    epoch           INT NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_leaderboard_epoch_rank ON leaderboard(epoch, rank);
CREATE INDEX IF NOT EXISTS idx_leaderboard_team ON leaderboard(team_id, created_at DESC);

COMMIT;
