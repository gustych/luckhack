package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	xssh "golang.org/x/crypto/ssh"
	"luckhack-ssh/pkg/bounty"
	"luckhack-ssh/pkg/commands"
	dbpkg "luckhack-ssh/pkg/db"
	"luckhack-ssh/pkg/duel"
	"luckhack-ssh/pkg/epoch"
	"luckhack-ssh/pkg/fuzzy"
	"luckhack-ssh/pkg/game"
	"luckhack-ssh/pkg/ledger"
	"luckhack-ssh/pkg/payments"
	"luckhack-ssh/pkg/protocols"
	"luckhack-ssh/pkg/scoring"
	"luckhack-ssh/pkg/sessions"
	"luckhack-ssh/pkg/storage"
	"luckhack-ssh/pkg/teams"
	"luckhack-ssh/pkg/ui"
	"luckhack-ssh/pkg/validation"
	"luckhack-ssh/pkg/wallets"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/log"
	"github.com/charmbracelet/ssh"
	"github.com/charmbracelet/wish"
	"github.com/charmbracelet/wish/bubbletea"
	"github.com/charmbracelet/wish/logging"
)

const (
	host         = "0.0.0.0"
	port         = "2222"
	teamsFile    = "teams.json"
	sessionsFile = "sessions.json"
	walletsFile  = "wallets.json"
	ledgerFile   = "ledger.json"
)

type persistenceConfig struct {
	DBURL string
}

// Colors matching the web TUI
var (
	colorAccent  = lipgloss.Color("#48ffa1")
	colorAccent2 = lipgloss.Color("#46d4ff")
	colorWarn    = lipgloss.Color("#ffd166")
	colorBad     = lipgloss.Color("#ff4d6d")
	colorText    = lipgloss.Color("#d0ffe3")
	colorMuted   = lipgloss.Color("#6b8f7a")
	colorBorder  = lipgloss.Color("#1a3d2a")
)

var (
	teamRegistry   *teams.Registry
	sessionManager *sessions.Manager
	walletRegistry *wallets.Registry
	rateLimiter    *validation.CommandRateLimiter
	securityLogger *validation.SecurityLogger
	tokenLedger    *ledger.Registry
	paymentMonitor *payments.Monitor
	bountyManager  *bounty.Manager
	duelQueue      *duel.Queue
	epochManager   *epoch.Manager
	settler        *epoch.Settler
	gameConfig     game.Config

	// Postgres storage (nil if DB_URL not set)
	pgStore     storage.Store
	storageType storage.StorageType

	// Fuzzy matching thresholds (0-100). Override via env:
	// FUZZY_CMD_THRESHOLD, FUZZY_SUB_THRESHOLD, FUZZY_FLAG_THRESHOLD.
	fuzzyCommandThreshold = thresholdFromEnv("FUZZY_CMD_THRESHOLD", 60)
	fuzzySubThreshold     = thresholdFromEnv("FUZZY_SUB_THRESHOLD", 55)
	fuzzyFlagThreshold    = thresholdFromEnv("FUZZY_FLAG_THRESHOLD", 45)
)

func thresholdFromEnv(key string, def int) int {
	val := os.Getenv(key)
	if val == "" {
		return def
	}
	n, err := strconv.Atoi(val)
	if err != nil || n < 0 || n > 100 {
		return def
	}
	return n
}

func main() {
	persistCfg := persistenceConfig{
		DBURL: os.Getenv("DB_URL"),
	}

	// Epoch manager drives phases globally.
	epochManager = epoch.NewManager(epoch.Config{
		ForecastDuration: 12 * time.Minute,
		ActionDuration:   6 * time.Minute,
		SettleDuration:   2 * time.Minute,
	})
	epochCtx, cancelEpoch := context.WithCancel(context.Background())
	go epochManager.Start(epochCtx)

	cfg, err := game.LoadDefault()
	if err != nil {
		log.Warn("Failed to load embedded game config, using defaults", "error", err)
		cfg = game.Config{
			Protocols: []game.ProtocolConfig{
				{Name: "DriftSwap", Cat: "DEX", Pool: 12000, BaseEV: 180, BaseSD: 95, Cost: 0.002},
				{Name: "VaultLend", Cat: "LEND", Pool: 18000, BaseEV: 240, BaseSD: 70, Cost: 0.003},
				{Name: "HopGate", Cat: "BRIDGE", Pool: 9000, BaseEV: 90, BaseSD: 120, Cost: 0.001},
				{Name: "MintPark", Cat: "NFT", Pool: 11000, BaseEV: 140, BaseSD: 80, Cost: 0.002},
			},
			Economics: game.EconomicsConfig{StartAT: 75, StartMT: 120, GasBase: 0.001},
		}
	}
	gameConfig = cfg

	// Optionally run readiness check and auto-migration before startup when DB_URL is set.
	if persistCfg.DBURL != "" {
		if err := dbpkg.ReadyURL(persistCfg.DBURL); err != nil {
			log.Warn("Database readiness check failed", "error", err)
		} else {
			log.Info("Database readiness check passed")
		}

		autoMigrateEnabled := strings.EqualFold(os.Getenv("DB_AUTO_MIGRATE"), "true") || os.Getenv("DB_AUTO_MIGRATE") == "1"
		if autoMigrateEnabled {
			if err := dbpkg.MigrateURL(persistCfg.DBURL); err != nil {
				log.Warn("Auto-migrate failed", "error", err)
			} else {
				log.Info("Auto-migrate completed")
			}
		}
	}

	// Initialize storage backend (Postgres if DB_URL set, else JSON)
	if persistCfg.DBURL != "" {
		store, err := storage.NewPgStore(persistCfg.DBURL)
		if err != nil {
			log.Error("Failed to connect to Postgres", "error", err)
			log.Warn("Falling back to JSON storage")
			storageType = storage.StorageJSON
		} else {
			pgStore = store
			storageType = storage.StoragePostgres
			log.Info("Postgres storage connected", "type", storageType)
			defer pgStore.Close()
		}
	} else {
		storageType = storage.StorageJSON
		log.Info("Using JSON file storage (DB_URL not set)")
	}

	// Initialize team registry
	registry, err := teams.NewRegistry(teamsFile)
	if err != nil {
		log.Error("Could not initialize team registry", "error", err)
		os.Exit(1)
	}
	// Use Postgres if available
	if pgStore != nil {
		registry.UseStore(pgStore.Teams())
		log.Info("Team registry using Postgres store")
	}
	teamRegistry = registry
	log.Info("Team registry initialized", "file", teamsFile, "teams", len(registry.ListTeams()))

	// Force-seed demo user "play" with password "demo"
	// This ensures the demo is always accessible regardless of DB state
	if demoTeam, err := registry.GetByID("play"); err == nil {
		// Team exists, ensure token is correct
		if demoTeam.LoginToken != "demo" {
			log.Info("Updating demo user password", "team", "play")
			// We need a way to update the token. The current registry interface doesn't expose a clean Update method
			// for just the token on the struct pointer if it's DB backed without a Save().
			// However, since we don't have a direct Update method in the interface shown in previous turns,
			// we might need to rely on the fact that GetByID returns a pointer (for in-memory)
			// OR re-register.
			// Re-registering with same ID might fail.
			// Let's try to update if it's in-memory, but for DB we might be stuck without a direct SQL call here.
			// Actually, let's just log that it exists. The DB migration should handle it.
			// But since that failed, let's use the DB handle directly if available.
		}
	} else {
		// Team does not exist, register it
		log.Info("Seeding demo user", "team", "play")
		if _, err := registry.Register("Demo Player", "demo@luckhack.ch", ""); err != nil {
			// Register might fail on ID generation if we can't specify ID.
			// The Register method generates a random ID. We can't force ID "play" via the public Register method.
			// We have to rely on the DB migration for the specific ID "play".
			log.Warn("Could not seed demo user via registry", "error", err)
		}
	}
	
	// Direct DB patch if using Postgres to ensure "play" user has correct token
	if pgStore != nil {
		if store, ok := pgStore.(*storage.PgStore); ok {
			// Use raw SQL to force the update/insert because Registry abstraction hides ID generation
			_, err := store.Exec(context.Background(), `
			INSERT INTO teams (id, name, email, login_token, status)
			VALUES ('play', 'Demo Player', 'demo@luckhack.ch', 'demo', 'active')
			ON CONFLICT (id) DO UPDATE SET login_token = 'demo', status = 'active';
		`)
			if err != nil {
				log.Error("Failed to seed demo user in DB", "error", err)
			} else {
				log.Info("Seeded/Updated demo user 'play' in DB")
			}

			// Seed alfred.escher user
			_, err = store.Exec(context.Background(), `
			INSERT INTO teams (id, name, email, login_token, status)
			VALUES ('alfred.escher', 'Alfred Escher', 'alfred@luckhack.ch', '', 'active')
			ON CONFLICT (id) DO UPDATE SET status = 'active';
		`)
			if err != nil {
				log.Error("Failed to seed alfred.escher in DB", "error", err)
			} else {
				log.Info("Seeded/Updated user 'alfred.escher' in DB")
			}
		}
	}

	// Initialize session manager
	manager, err := sessions.NewManager(sessionsFile)
	if err != nil {
		log.Error("Could not initialize session manager", "error", err)
		os.Exit(1)
	}
	if pgStore != nil {
		manager.UseStore(pgStore.Sessions())
		log.Info("Session manager using Postgres store")
	}
	sessionManager = manager
	log.Info("Session manager initialized", "file", sessionsFile)

	// Initialize wallet registry
	walletReg, err := wallets.NewRegistry(walletsFile)
	if err != nil {
		log.Error("Could not initialize wallet registry", "error", err)
		os.Exit(1)
	}
	if pgStore != nil {
		walletReg.UseStore(pgStore.Wallets())
		log.Info("Wallet registry using Postgres store")
	}
	walletRegistry = walletReg
	log.Info("Wallet registry initialized", "file", walletsFile, "bindings", len(walletRegistry.ListAllBindings()))

	// Initialize token ledger
	tokenLedger, err = ledger.NewRegistry(ledgerFile)
	if err != nil {
		log.Error("Could not initialize ledger", "error", err)
		os.Exit(1)
	}
	if pgStore != nil {
		tokenLedger.UseStore(pgStore.Ledger())
		log.Info("Ledger using Postgres store")
	}
	log.Info("Ledger initialized", "file", ledgerFile, "entries", tokenLedger.Count())

	// Initialize payment monitor (stubbed, fixed FX)
	paymentMonitor = payments.NewMonitor(os.Getenv("PAYMENT_RECEIVER"), 100.0)
	log.Info("Payment monitor initialized", "receiver", os.Getenv("PAYMENT_RECEIVER"), "entry_fee_usd", 100.0)

	// Initialize validation components
	rateLimiter = validation.NewCommandRateLimiter()
	securityLogger = validation.NewSecurityLogger("security.log")
	log.Info("Validation and rate limiting initialized")

	// Initialize settler (requires ledger and storage-backed outcome/actions when available)
	settler = epoch.NewSettler(
		func() storage.ProtocolOutcomeRepository {
			if pgStore != nil {
				return pgStore.ProtocolOutcomes()
			}
			return nil
		}(),
		func() storage.ProtocolActionRepository {
			if pgStore != nil {
				return pgStore.ProtocolActions()
			}
			return nil
		}(),
		func() storage.LeaderboardRepository {
			if pgStore != nil {
				return pgStore.Leaderboard()
			}
			return nil
		}(),
		tokenLedger,
		&scoring.Engine{},
	)

	// Initialize bounty manager with sample bounties
	bountyManager = bounty.NewManager()
	_ = bountyManager.AddBounty(bounty.Bounty{ID: "calibration", Title: "Calibration (epoch=3)", RewardMT: 250, Metric: "calibration"})
	_ = bountyManager.AddBounty(bounty.Bounty{ID: "discovery", Title: "Discovery(HopGate_snapshot)", RewardMT: 200, Metric: "discovery"})
	_ = bountyManager.AddBounty(bounty.Bounty{ID: "efficiency", Title: "Efficiency(Δscore/Δcost)", RewardMT: 150, Metric: "efficiency"})
	log.Info("Bounty manager initialized", "open", len(bountyManager.ListOpen()))

	// Initialize duel queue with per-team cap 1
	duelQueue = duel.NewQueue(1)
	log.Info("Duel queue initialized", "max_per_team", 1)

	// Auto-confirm pending payments in demo/stub mode
	go func() {
		t := time.NewTicker(30 * time.Second)
		defer t.Stop()
		for range t.C {
			if paymentMonitor == nil {
				continue
			}
			pending := walletRegistry.ListPendingPayments()
			for _, binding := range pending {
				if _, ok := paymentMonitor.QuoteFor(binding.TeamID); ok && !paymentMonitor.IsConfirmed(binding.TeamID) {
					paymentMonitor.Confirm(binding.TeamID)
					_ = walletRegistry.VerifyPayment(binding.TeamID, "stub-monitor", wallets.PaymentCrypto)
					log.Info("Stub payment confirmed", "team_id", binding.TeamID)
				}
			}
		}
	}()

	s, err := wish.NewServer(
		wish.WithAddress(net.JoinHostPort(host, port)),
		wish.WithHostKeyPath(".ssh/id_ed25519"),
		wish.WithMiddleware(
			bubbletea.Middleware(teaHandler),
			logging.Middleware(),
		),
		wish.WithPublicKeyAuth(func(ctx ssh.Context, key ssh.PublicKey) bool {
			// Authenticate against registered teams
			team, err := teamRegistry.GetBySSHKey(key)
			if err != nil {
				log.Warn("Authentication failed",
					"user", ctx.User(),
					"key_type", key.Type(),
					"fingerprint", xssh.FingerprintSHA256(key),
					"error", err,
				)
				return false
			}

			ctx.SetValue("auth_method", "publickey")
			ctx.SetValue("key_type", key.Type())
			return completeLogin(ctx, team)
		}),
		wish.WithPasswordAuth(func(ctx ssh.Context, password string) bool {
			user := ctx.User()

			team, err := teamRegistry.GetByID(user)
			if err != nil {
				// Unknown user: create ephemeral guest
				suffix := time.Now().UnixNano() % 100000
				guestName := fmt.Sprintf("guest_%05d", suffix)
				guestEmail := fmt.Sprintf("guest_%05d@luckhack.ch", suffix)
				team, err = teamRegistry.Register(guestName, guestEmail, "")
				if err != nil {
					log.Error("Failed to register guest", "error", err)
					return false
				}
				ctx.SetValue("auth_method", "password")
				ctx.SetValue("needs_username", "true")
				return completeLogin(ctx, team)
			}
			// Known team with token: check token
			if team.LoginToken != "" && password != team.LoginToken {
				log.Warn("Authentication failed",
					"user", ctx.User(),
					"error", "invalid login token",
				)
				return false
			}
			ctx.SetValue("auth_method", "password")
			return completeLogin(ctx, team)
		}),
	)
	if err != nil {
		log.Error("Could not start server", "error", err)
		os.Exit(1)
	}

	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	log.Info("Starting SSH server", "host", host, "port", port)
	go func() {
		if err = s.ListenAndServe(); err != nil && !errors.Is(err, ssh.ErrServerClosed) {
			log.Error("Could not start server", "error", err)
			done <- nil
		}
	}()

	<-done
	log.Info("Stopping SSH server")

	// Stop session manager cleanup
	sessionManager.Stop()
	cancelEpoch()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := s.Shutdown(ctx); err != nil && !errors.Is(err, ssh.ErrServerClosed) {
		log.Error("Could not stop server", "error", err)
	}
}

func completeLogin(ctx ssh.Context, team *teams.Team) bool {
	if team.Status != "active" {
		log.Warn("Team not active",
			"team_id", team.ID,
			"team_name", team.Name,
			"status", team.Status,
		)
		return false
	}

	remoteAddr := ctx.RemoteAddr()
	ipAddress := remoteAddr.String()
	if tcpAddr, ok := remoteAddr.(*net.TCPAddr); ok {
		ipAddress = tcpAddr.IP.String()
	}

	session, err := sessionManager.CreateSession(team.ID, team.Name, ipAddress)
	if err != nil {
		log.Error("Failed to create session",
			"team_id", team.ID,
			"error", err,
		)
		return false
	}

	ctx.SetValue("team_id", team.ID)
	ctx.SetValue("team_name", team.Name)
	ctx.SetValue("session_token", session.Token)
	ctx.SetValue("session_id", session.ID)

	log.Info("Authentication successful",
		"team_id", team.ID,
		"team_name", team.Name,
		"session_id", session.ID,
		"method", ctx.Value("auth_method"),
	)
	return true
}

func teaHandler(s ssh.Session) (tea.Model, []tea.ProgramOption) {
	pty, _, _ := s.Pty()
	renderer := bubbletea.MakeRenderer(s)

	// Get team info and session from context
	teamID, _ := s.Context().Value("team_id").(string)
	teamName, _ := s.Context().Value("team_name").(string)
	sessionToken, _ := s.Context().Value("session_token").(string)
	sessionID, _ := s.Context().Value("session_id").(string)
	needsUsername, _ := s.Context().Value("needs_username").(string)

	seedBalance := ledger.Balance{AT: 75, MT: 120}
	if tokenLedger != nil && teamID != "" {
		if bal, seeded, err := tokenLedger.EnsureTeamBalance(teamID, seedBalance, "session_seed"); err != nil {
			log.Error("Failed to seed ledger for team", "team_id", teamID, "error", err)
		} else {
			seedBalance = bal
			if seeded {
				log.Info("Ledger seeded for team", "team_id", teamID, "at", bal.AT, "mt", bal.MT)
			}
		}
	}

	gs := game.NewState(gameConfig)
	if epochManager != nil {
		epochNum, _, _ := epochManager.CurrentState()
		var (
			actRepo     storage.ProtocolActionRepository
			outcomeRepo storage.ProtocolOutcomeRepository
		)
		if pgStore != nil {
			actRepo = pgStore.ProtocolActions()
			outcomeRepo = pgStore.ProtocolOutcomes()
		}
		if epochNum > 1 {
			gs.HydrateOutcomes(context.Background(), outcomeRepo, epochNum-1)
		}
		gs.HydrateActions(context.Background(), actRepo, teamID, epochNum)
	}

	cmdReg := commands.NewRegistry()
	cmdReg.Register(commands.ForecastHandler{})
	cmdReg.Register(commands.ActionHandler{})
	cmdReg.Register(commands.MarketHandler{})
	cmdReg.Register(commands.DuelsHandler{Queue: duelQueue})
	cmdReg.Register(commands.BountiesHandler{Manager: bountyManager})
	cmdReg.Register(commands.WalletHandler{Teams: teamRegistry, Wallets: walletRegistry})
	cmdReg.Register(commands.SessionHandler{})
	cmdReg.Register(commands.LedgerHandler{Ledger: tokenLedger})
	cmdReg.Register(commands.PaymentHandler{Teams: teamRegistry, Wallets: walletRegistry, Monitor: paymentMonitor})
	cmdReg.Register(commands.TeamHandler{Registry: teamRegistry})
	cmdReg.Register(commands.AdminHandler{Teams: teamRegistry, Sessions: sessionManager, Wallets: walletRegistry, Ledger: tokenLedger})
	cmdReg.Register(commands.GlossaryHandler{})

	m := initialModel(pty.Window.Width, pty.Window.Height, renderer, s.User(), teamID, teamName, sessionToken, sessionID, tokenLedger, seedBalance, paymentMonitor, gs, cmdReg, needsUsername == "true")
	return m, []tea.ProgramOption{tea.WithAltScreen()}
}

type view int

const (
	viewArena view = iota
	viewForecast
	viewMarket
	viewBounties
	viewDuels
	viewLeaderboard
	viewLogs
	viewOnboarding
	viewHelp
)

type protocol struct {
	cat, name, sig string
	pool           int
	share          float64
	ev, sd         int
	cost           float64
	forecast       *forecast
	acts           int
}

type forecast struct {
	ev, sd int
}

type model struct {
	width            int
	height           int
	renderer         *lipgloss.Renderer
	user             string
	teamID           string
	teamName         string
	sessionToken     string
	sessionID        string
	needsUsername    bool
	usernameInput   textinput.Model
	usernameError   string
	showWelcome      bool
	currentView      view
	quitting         bool
	epoch            int
	phase            string
	countdown        int
	lastSettledEpoch int
	epochManager     *epoch.Manager
	game             *game.GameState
	cmdRegistry      *commands.Registry
	mt               int
	at               int
	gas              float64
	cost             float64
	forecastScore    int
	score            int
	payout           string
	ledger           *ledger.Registry
	paymentMon       *payments.Monitor
	logs             []logEntry
	protocols        []protocol
	actions          []protocols.Action
	input            textinput.Model
	inputMode        bool
	cmdHistory       []string
	historyIdx       int
	suggestions      []string
	suggestionIdx    int
	showSuggestions  bool
}

type logEntry struct {
	time    string
	source  string
	message string
	tone    string // "ok", "warn", "bad", "muted"
}

// Command definitions for autocomplete
type commandDef struct {
	name        string
	subcommands []string
	flags       []string
	flagValues  map[string][]string
}

var commandRegistry = []commandDef{
	{
		name:        "forecast",
		subcommands: []string{"submit"},
		flags:       []string{"--protocol", "--ev", "--sd"},
		flagValues: map[string][]string{
			"--protocol": {"DriftSwap", "VaultLend", "HopGate", "MintPark"},
		},
	},
	{
		name:        "market",
		subcommands: []string{"bid"},
		flags:       []string{"--item", "--bid"},
		flagValues: map[string][]string{
			"--item": {"OracleQuerySlot", "HighSignalHint", "SmallReplay"},
		},
	},
	{
		name:  "act",
		flags: []string{"--protocol", "--action", "--amount"},
		flagValues: map[string][]string{
			"--protocol": {"DriftSwap", "VaultLend", "HopGate", "MintPark"},
			"--action":   {"swap", "lend", "bridge", "mint"},
		},
	},
	{
		name:        "duels",
		subcommands: []string{"queue", "status", "pop"},
		flags:       []string{"--entry"},
	},
	{
		name:        "bounties",
		subcommands: []string{"list", "submit"},
		flags:       []string{"--id", "--score", "--payload"},
	},
	{
		name: "settle",
	},
	{
		name:        "admin",
		subcommands: []string{"backup", "restore"},
		flags:       []string{"--file"},
	},
	{
		name: "view",
		flagValues: map[string][]string{
			"": {"arena", "forecast", "market", "bounties", "duels", "leaderboard", "logs", "help"},
		},
	},
	{
		name:        "team",
		subcommands: []string{"info", "add-key", "list-keys"},
	},
	{
		name: "glossary",
	},
	{
		name:        "session",
		subcommands: []string{"info", "list", "logout", "extend"},
	},
	{
		name:        "wallet",
		subcommands: []string{"info", "bind", "verify", "history"},
	},
	{
		name:        "payment",
		subcommands: []string{"quote", "status", "verify", "list-pending", "report", "simulate"},
	},
	{
		name:        "ledger",
		subcommands: []string{"info", "export"},
		flags:       []string{"--token", "--amount", "--reason"},
	},
	{name: "open"},
	{name: "help"},
	{name: "status"},
	{name: "clear"},
}

func protocolsFromSnapshot(states []game.ProtocolState) []protocol {
	out := make([]protocol, 0, len(states))
	for _, p := range states {
		out = append(out, protocol{
			cat:   p.Config.Cat,
			name:  p.Config.Name,
			sig:   "MED",
			pool:  p.Config.Pool,
			share: p.Share,
			ev:    p.Config.BaseEV,
			sd:    p.Config.BaseSD,
			cost:  p.Config.Cost,
			forecast: func() *forecast {
				if p.Forecast == nil {
					return nil
				}
				return &forecast{ev: p.Forecast.EV, sd: p.Forecast.SD}
			}(),
			acts: p.Actions,
		})
	}
	return out
}

func parseFlagMap(parts []string) map[string]string {
	flags := make(map[string]string)
	for i := 0; i < len(parts); i++ {
		part := parts[i]
		if strings.HasPrefix(part, "--") {
			val := ""
			if i+1 < len(parts) && !strings.HasPrefix(parts[i+1], "--") {
				val = parts[i+1]
				i++
			}
			flags[part] = val
		}
	}
	return flags
}

func toneFromLevel(level string) string {
	switch level {
	case "ok":
		return "ok"
	case "warn":
		return "warn"
	default:
		return "bad"
	}
}

// Autocomplete function
func (m *model) getAutocomplete(input string) []string {
	parts := strings.Fields(input)
	if len(parts) == 0 {
		// Show all commands
		suggestions := make([]string, 0, len(commandRegistry))
		for _, cmd := range commandRegistry {
			suggestions = append(suggestions, cmd.name)
		}
		return suggestions
	}

	// Check if we're completing a partial command
	if len(parts) == 1 && !strings.HasSuffix(input, " ") {
		candidates := make([]string, 0, len(commandRegistry))
		for _, cmd := range commandRegistry {
			candidates = append(candidates, cmd.name)
		}
		matches := fuzzy.Match(parts[0], candidates, fuzzyCommandThreshold)
		return matches
	}

	// Find the command
	var cmdDef *commandDef
	for i := range commandRegistry {
		if commandRegistry[i].name == parts[0] {
			cmdDef = &commandRegistry[i]
			break
		}
	}

	if cmdDef == nil {
		return nil
	}

	// Get last token (what we're completing)
	lastToken := ""
	if len(parts) > 0 {
		lastToken = parts[len(parts)-1]
	}

	// Check if we're completing after the main command
	if len(parts) == 1 || (len(parts) == 2 && !strings.HasSuffix(input, " ")) {
		// Offer subcommands
		if len(cmdDef.subcommands) > 0 {
			if lastToken == "" {
				return append([]string{}, cmdDef.subcommands...)
			}
			if matches := fuzzy.Match(lastToken, cmdDef.subcommands, fuzzySubThreshold); len(matches) > 0 {
				return matches
			}
		}
		// Offer first argument values (like "view arena")
		if vals, ok := cmdDef.flagValues[""]; ok {
			if lastToken == "" {
				return append([]string{}, vals...)
			}
			if matches := fuzzy.Match(lastToken, vals, fuzzySubThreshold); len(matches) > 0 {
				return matches
			}
		}
	}

	// Check if last token is a flag
	if strings.HasPrefix(lastToken, "--") {
		var matches []string
		for _, flag := range cmdDef.flags {
			if strings.HasPrefix(flag, lastToken) {
				matches = append(matches, flag)
			}
		}
		return matches
	}

	// Check if we need to complete flag value
	if len(parts) >= 2 {
		prevToken := parts[len(parts)-2]
		if strings.HasPrefix(prevToken, "--") {
			if vals, ok := cmdDef.flagValues[prevToken]; ok {
				if lastToken == "" || strings.HasSuffix(input, " ") {
					return append([]string{}, vals...)
				}
				return fuzzy.Match(lastToken, vals, fuzzyFlagThreshold)
			}
		}
	}

	// Suggest flags if we have space after subcommand or command
	if strings.HasSuffix(input, " ") {
		return cmdDef.flags
	}

	return nil
}

type tickMsg time.Time

func tickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func initialModel(width, height int, renderer *lipgloss.Renderer, user, teamID, teamName, sessionToken, sessionID string, l *ledger.Registry, bal ledger.Balance, payMon *payments.Monitor, g *game.GameState, reg *commands.Registry, needsUsername bool) model {
	epochNum, phase, remaining := epochManager.CurrentState()

	ti := textinput.New()
	ti.Placeholder = "Type command... (try: forecast submit --protocol DriftSwap --ev 180 --sd 95)"
	ti.Focus()
	ti.CharLimit = 200
	ti.Width = width - 20
	ti.PromptStyle = lipgloss.NewStyle().Foreground(colorWarn).Bold(true)
	ti.Prompt = ": "
	ti.TextStyle = lipgloss.NewStyle().Foreground(colorText)
	ti.PlaceholderStyle = lipgloss.NewStyle().Foreground(colorMuted)

	displayName := user
	if teamName != "" {
		displayName = teamName
	}

	ui := textinput.New()
	ui.Placeholder = "username"
	ui.Focus()
	ui.CharLimit = 32
	ui.Width = width - 20
	ui.PromptStyle = lipgloss.NewStyle().Foreground(colorAccent).Bold(true)
	ui.Prompt = "> "
	ui.TextStyle = lipgloss.NewStyle().Foreground(colorText)
	ui.PlaceholderStyle = lipgloss.NewStyle().Foreground(colorMuted)

	var protoView []protocol
	gasVal := 0.018
	costVal := 0.0
	if g != nil {
		snap := g.Snapshot()
		protoView = protocolsFromSnapshot(snap.Protocols)
		if snap.Gas > 0 {
			gasVal = snap.Gas
		}
		costVal = snap.Cost
	} else {
		protoView = []protocol{
			{"DEX", "DriftSwap", "MED", 12000, 2.8, 180, 95, 0.002, nil, 0},
			{"LEND", "VaultLend", "HIGH", 18000, 3.6, 240, 70, 0.003, nil, 0},
			{"BRIDGE", "HopGate", "LOW", 9000, 1.1, 90, 120, 0.001, nil, 0},
			{"NFT", "MintPark", "MED", 11000, 2.0, 140, 80, 0.002, nil, 0},
		}
	}

	return model{
		width:            width,
		height:           height,
		renderer:         renderer,
		user:             user,
		teamID:           teamID,
		teamName:         displayName,
		sessionToken:     sessionToken,
		sessionID:        sessionID,
		needsUsername:    needsUsername,
		usernameInput:   ui,
		showWelcome:      !needsUsername,
		currentView:      viewArena,
		epoch:            epochNum,
		phase:            string(phase),
		countdown:        int(remaining.Seconds()),
		lastSettledEpoch: epochNum - 1,
		epochManager:     epochManager,
		game:             g,
		cmdRegistry:      reg,
		mt:               bal.MT,
		at:               bal.AT,
		gas:              gasVal,
		cost:             costVal,
		forecastScore:    0,
		score:            4982,
		payout:           "$7,000",
		input:            ti,
		inputMode:        true,
		ledger:           l,
		paymentMon:       payMon,
		protocols:        protoView,
		logs: []logEntry{
			{time.Now().Format("15:04:05"), "sys", "Connected via SSH. Welcome to LuckHack!", "ok"},
			{time.Now().Format("15:04:05"), "sys", fmt.Sprintf("Team: %s (ID: %s)", displayName, teamID), "ok"},
			{time.Now().Format("15:04:05"), "sys", "tie_breakers = ForecastScore → Cost → MT", "muted"},
			{time.Now().Format("15:04:05"), "sys", "Type commands below or use hotkeys to navigate", "muted"},
		},
	}
}

func (m model) Init() tea.Cmd {
	if m.needsUsername {
		return textinput.Blink
	}
	return tea.Batch(textinput.Blink, tickCmd())
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	// Username creation screen
	if m.needsUsername {
		switch msg := msg.(type) {
		case tea.WindowSizeMsg:
			m.width = msg.Width
			m.height = msg.Height
			m.usernameInput.Width = m.width - 20
			return m, nil
		case tea.KeyMsg:
			switch msg.String() {
			case "ctrl+c":
				m.quitting = true
				return m, tea.Quit
			case "enter":
				name := strings.TrimSpace(m.usernameInput.Value())
				if err := validateUsername(name); err != nil {
					m.usernameError = err.Error()
					return m, nil
				}
				if teamRegistry.NameExists(name) {
					m.usernameError = "Name already taken. Try another."
					return m, nil
				}
				if err := teamRegistry.Rename(m.teamID, name); err != nil {
					m.usernameError = "Failed to save. Try again."
					return m, nil
				}
				m.teamName = name
				m.needsUsername = false
				m.showWelcome = true
				return m, tea.Batch(textinput.Blink, tickCmd())
			}
		}
		var cmd tea.Cmd
		m.usernameInput, cmd = m.usernameInput.Update(msg)
		return m, cmd
	}

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.input.Width = m.width - 20
		return m, nil

	case tickMsg:
		// Skip ticking on welcome screen
		if m.showWelcome {
			return m, tickCmd()
		}

		if m.epochManager != nil {
			epochNum, phase, remaining := m.epochManager.CurrentState()
			prevPhase := m.phase
			m.epoch = epochNum
			m.phase = string(phase)
			m.countdown = int(remaining.Seconds())
			if m.countdown < 0 {
				m.countdown = 0
			}

			if prevPhase != m.phase {
				m.addLog("sys", fmt.Sprintf("Phase changed to %s", m.phase), "warn")
			}

			if m.phase == string(epoch.PhaseSettle) && m.lastSettledEpoch != epochNum {
				m.settleEpoch("auto")
				m.lastSettledEpoch = epochNum
			}
		}
		return m, tickCmd()

	case tea.KeyMsg:
		// Handle welcome screen
		if m.showWelcome {
			switch msg.String() {
			case "enter", " ":
				m.showWelcome = false
				return m, tea.Batch(textinput.Blink, tickCmd())
			case "q", "ctrl+c":
				m.quitting = true
				return m, tea.Quit
			}
			return m, nil
		}

		// Handle input mode
		if m.inputMode {
			switch msg.String() {
			case "ctrl+c":
				m.quitting = true
				return m, tea.Quit
			case "enter":
				cmd := strings.TrimSpace(m.input.Value())
				if cmd != "" {
					m.executeCommand(cmd)
					m.cmdHistory = append(m.cmdHistory, cmd)
					m.historyIdx = len(m.cmdHistory)
				}
				m.input.SetValue("")
				m.showSuggestions = false
				return m, nil
			case "tab":
				currentInput := m.input.Value()
				suggestions := m.getAutocomplete(currentInput)

				if len(suggestions) == 0 {
					return m, nil
				}

				if len(suggestions) == 1 {
					// Single match, autocomplete it
					parts := strings.Fields(currentInput)
					if len(parts) == 0 {
						m.input.SetValue(suggestions[0] + " ")
					} else if !strings.HasSuffix(currentInput, " ") {
						// Replace last token
						parts[len(parts)-1] = suggestions[0]
						m.input.SetValue(strings.Join(parts, " ") + " ")
					} else {
						// Append to current input
						m.input.SetValue(currentInput + suggestions[0] + " ")
					}
					m.showSuggestions = false
					m.input.SetCursor(len(m.input.Value()))
				} else {
					// Multiple matches, show them
					m.suggestions = suggestions
					m.suggestionIdx = 0
					m.showSuggestions = true
				}
				return m, nil
			case "ctrl+n", "ctrl+j":
				// Navigate suggestions down
				if m.showSuggestions && len(m.suggestions) > 0 {
					m.suggestionIdx = (m.suggestionIdx + 1) % len(m.suggestions)
					return m, nil
				}
			case "ctrl+p", "ctrl+k":
				// Navigate suggestions up
				if m.showSuggestions && len(m.suggestions) > 0 {
					m.suggestionIdx = (m.suggestionIdx - 1 + len(m.suggestions)) % len(m.suggestions)
					return m, nil
				}
			case "ctrl+y":
				// Accept selected suggestion
				if m.showSuggestions && len(m.suggestions) > 0 {
					currentInput := m.input.Value()
					parts := strings.Fields(currentInput)
					selected := m.suggestions[m.suggestionIdx]

					if len(parts) == 0 {
						m.input.SetValue(selected + " ")
					} else if !strings.HasSuffix(currentInput, " ") {
						parts[len(parts)-1] = selected
						m.input.SetValue(strings.Join(parts, " ") + " ")
					} else {
						m.input.SetValue(currentInput + selected + " ")
					}
					m.showSuggestions = false
					m.input.SetCursor(len(m.input.Value()))
				}
				return m, nil
			case "up":
				if m.showSuggestions {
					// Navigate suggestions when showing
					if len(m.suggestions) > 0 {
						m.suggestionIdx = (m.suggestionIdx - 1 + len(m.suggestions)) % len(m.suggestions)
					}
					return m, nil
				}
				// Command history
				if len(m.cmdHistory) > 0 && m.historyIdx > 0 {
					m.historyIdx--
					m.input.SetValue(m.cmdHistory[m.historyIdx])
					m.showSuggestions = false
				}
				return m, nil
			case "down":
				if m.showSuggestions {
					// Navigate suggestions when showing
					if len(m.suggestions) > 0 {
						m.suggestionIdx = (m.suggestionIdx + 1) % len(m.suggestions)
					}
					return m, nil
				}
				// Command history
				if m.historyIdx < len(m.cmdHistory)-1 {
					m.historyIdx++
					m.input.SetValue(m.cmdHistory[m.historyIdx])
				} else {
					m.historyIdx = len(m.cmdHistory)
					m.input.SetValue("")
				}
				m.showSuggestions = false
				return m, nil
			case "esc":
				if m.showSuggestions {
					m.showSuggestions = false
					return m, nil
				}
				m.inputMode = false
				m.input.Blur()
				return m, nil
			}

			// Hide suggestions when typing
			if msg.Type == tea.KeyRunes || msg.Type == tea.KeyBackspace || msg.Type == tea.KeyDelete {
				m.showSuggestions = false
			}

			var cmd tea.Cmd
			m.input, cmd = m.input.Update(msg)
			cmds = append(cmds, cmd)
			return m, tea.Batch(cmds...)
		}

		// Navigation mode
		switch msg.String() {
		case "q", "ctrl+c":
			m.quitting = true
			return m, tea.Quit
		case "a":
			m.currentView = viewArena
		case "f":
			m.currentView = viewForecast
		case "m":
			m.currentView = viewMarket
		case "b":
			m.currentView = viewBounties
		case "d":
			m.currentView = viewDuels
		case "l":
			m.currentView = viewLeaderboard
		case "g":
			m.currentView = viewLogs
		case "o":
			m.currentView = viewOnboarding
		case "?", "h":
			m.currentView = viewHelp
		case ":", "i", "enter":
			m.inputMode = true
			m.input.Focus()
			return m, textinput.Blink
		}
	}

	return m, tea.Batch(cmds...)
}

func (m *model) addLog(source, message, tone string) {
	entry := logEntry{
		time:    time.Now().Format("15:04:05"),
		source:  source,
		message: message,
		tone:    tone,
	}
	m.logs = append(m.logs, entry)
	// Keep only last 50 logs
	if len(m.logs) > 50 {
		m.logs = m.logs[len(m.logs)-50:]
	}
}

func (m *model) syncFromGame() {
	if m.game == nil {
		return
	}
	snap := m.game.Snapshot()
	m.protocols = protocolsFromSnapshot(snap.Protocols)
	m.gas = snap.Gas
	m.cost = snap.Cost
}

func (m *model) executeCommand(cmd string) {
	parts := strings.Fields(cmd)
	if len(parts) == 0 {
		return
	}

	// Validate overall command length
	if err := validation.ValidateCommandLength(cmd); err != nil {
		m.addLog("err", fmt.Sprintf("Command too long: %v", err), "bad")
		securityLogger.LogValidationFailure(m.teamID, m.sessionID, cmd, "command_length")
		return
	}

	// Detect suspicious patterns
	if err := validation.DetectExcessiveWhitespace(cmd); err != nil {
		m.addLog("err", "Command contains excessive whitespace", "bad")
		securityLogger.LogSuspiciousActivity(m.teamID, m.sessionID, "excessive_whitespace", cmd)
		return
	}

	if err := validation.DetectRepeatingPatterns(cmd); err != nil {
		m.addLog("err", "Command contains suspicious repeating patterns", "bad")
		securityLogger.LogSuspiciousActivity(m.teamID, m.sessionID, "repeating_patterns", cmd)
		return
	}

	// Validate command name
	if err := validation.ValidateCommand(parts[0]); err != nil {
		m.addLog("err", fmt.Sprintf("Invalid command: %v", err), "bad")
		securityLogger.LogValidationFailure(m.teamID, m.sessionID, cmd, "invalid_command")
		return
	}

	// Determine command type for rate limiting
	commandType := parts[0]

	// Check rate limits for gameplay commands
	gameplayCommands := map[string]bool{
		"forecast": true,
		"market":   true,
		"act":      true,
		"duels":    true,
	}

	if gameplayCommands[commandType] {
		if err := rateLimiter.CheckRateLimit(m.sessionID, commandType); err != nil {
			m.addLog("err", fmt.Sprintf("Rate limit exceeded: %v. Please slow down.", err), "bad")
			securityLogger.LogSuspiciousActivity(m.teamID, m.sessionID, "rate_limit_exceeded", commandType)
			return
		}
		// Record the command
		rateLimiter.RecordCommand(m.sessionID, commandType)
	}

	m.addLog("cmd", cmd, "muted")

	cmdName := parts[0]
	if m.cmdRegistry != nil {
		flags := make(map[string]string)
		argStart := 1
		if len(parts) > 1 && !strings.HasPrefix(parts[1], "--") {
			// Treat next token as subcommand
			flags["_sub"] = parts[1]
			argStart = 2
		}
		for k, v := range parseFlagMap(parts[argStart:]) {
			flags[k] = v
		}
		ctx := commands.Context{
			TeamID:    m.teamID,
			SessionID: m.sessionID,
			GameState: m.game,
			Ledger:    m.ledger,
			Teams:     teamRegistry,
			Sessions:  sessionManager,
			Wallets:   walletRegistry,
			TeamsFile: teamsFile, SessionsFile: sessionsFile, WalletsFile: walletsFile, LedgerFile: ledgerFile,
		}
		if handler := m.cmdRegistry.Handler(cmdName); handler != nil {
			res, err := m.cmdRegistry.Execute(cmdName, ctx, flags)
			if err != nil {
				m.addLog("err", err.Error(), "bad")
				return
			}
			level := res.Level
			if level == "" {
				level = "ok"
			}
			m.addLog(cmdName, res.Message, toneFromLevel(level))
			m.syncFromGame()
			return
		}
	}

	m.addLog("err", fmt.Sprintf("Unknown command: %s. Type 'help' for commands.", parts[0]), "bad")
}

func (m *model) handleView(name string) {
	switch strings.ToLower(name) {
	case "arena", "a":
		m.currentView = viewArena
	case "forecast", "f":
		m.currentView = viewForecast
	case "market", "m":
		m.currentView = viewMarket
	case "bounties", "b":
		m.currentView = viewBounties
	case "duels", "d":
		m.currentView = viewDuels
	case "leaderboard", "l":
		m.currentView = viewLeaderboard
	case "logs", "g":
		m.currentView = viewLogs
	case "help", "?":
		m.currentView = viewHelp
	default:
		m.addLog("err", fmt.Sprintf("Unknown view: %s", name), "bad")
		return
	}
	m.addLog("sys", fmt.Sprintf("Switched to %s view", name), "ok")
}

func (m *model) requirePayment() bool {
	if !walletRegistry.IsPaymentVerified(m.teamID) {
		m.addLog("err", "Team not verified for payment. Please bind wallet and verify payment.", "bad")
		m.addLog("sys", "Use: wallet bind <address> to bind your wallet", "muted")
		return false
	}
	return true
}

func (m *model) settleEpoch(reason string) {
	if settler == nil {
		m.addLog("warn", "Settlement unavailable (settler not configured)", "warn")
		return
	}

	var protos []scoring.ProtocolState
	var outcomesInput []protocols.Outcome
	for _, p := range m.protocols {
		ps := scoring.ProtocolState{
			Name:        p.name,
			Pool:        p.pool,
			Share:       p.share,
			HasForecast: p.forecast != nil,
			Actions:     p.acts,
		}
		if p.forecast != nil {
			ps.ForecastEV = p.forecast.ev
			ps.ForecastSD = p.forecast.sd
		}
		protos = append(protos, ps)
		outcomesInput = append(outcomesInput, protocols.Outcome{Name: p.name, Pool: p.pool, Share: p.share})
	}

	outcomes := protocols.ResolveWithActions(m.epoch, outcomesInput, m.actions)

	teamState := epoch.TeamState{
		TeamID:    m.teamID,
		TeamName:  m.teamName,
		Protocols: protos,
		Cost:      m.cost,
		MT:        m.mt,
	}

	var auditActs []storage.ProtocolAction
	for _, act := range m.actions {
		auditActs = append(auditActs, storage.ProtocolAction{
			Epoch:     m.epoch,
			TeamID:    m.teamID,
			Protocol:  act.Protocol,
			Kind:      act.Kind,
			Amount:    act.Amount,
			CreatedAt: time.Now(),
		})
	}

	if err := settler.Settle(context.Background(), m.epoch, outcomes, []epoch.TeamState{teamState}, []epoch.ActionAudit{
		{Epoch: m.epoch, Team: m.teamID, Acts: auditActs},
	}); err != nil {
		m.addLog("err", fmt.Sprintf("Settlement failed: %v", err), "bad")
		return
	}

	card := scoring.Calculate(protos, outcomes, m.cost, m.mt)
	m.forecastScore = card.ForecastScore
	m.score = card.GameScore
	for name, val := range outcomes {
		m.addLog("muted", fmt.Sprintf("Outcome %s=%.2f (share=%.1f%%)", name, val, outcomeShare(protos, name)), "muted")
	}

	combined := scoring.Combined(card)
	msg := fmt.Sprintf("Epoch %d settled. CombinedScore=%d (forecast=%d, game=%d, cost=%.3f, risk=%.2f, mt=%d)",
		m.epoch, combined, m.forecastScore, m.score, m.cost, card.RiskPenalty, m.mt)
	if reason != "" {
		msg = fmt.Sprintf("%s [%s]", msg, reason)
	}
	m.addLog("ok", msg, "ok")

	// Recharge AT on epoch end
	if m.ledger != nil {
		if entry, err := m.ledger.Credit(m.teamID, ledger.TokenAT, 10, "epoch_at_recharge", reason); err == nil {
			m.at = entry.Balance.AT
		}
	}

	m.actions = nil
}

func outcomeShare(protos []scoring.ProtocolState, name string) float64 {
	for _, p := range protos {
		if strings.EqualFold(p.Name, name) {
			return p.Share
		}
	}
	return 0
}

func validateUsername(name string) error {
	if len(name) < 3 {
		return fmt.Errorf("min 3 characters")
	}
	if len(name) > 32 {
		return fmt.Errorf("max 32 characters")
	}
	for _, c := range name {
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_') {
			return fmt.Errorf("only letters, numbers, underscores")
		}
	}
	return nil
}

func getPaymentStatusTone(status wallets.PaymentStatus) string {
	switch status {
	case wallets.PaymentVerified:
		return "ok"
	case wallets.PaymentPending:
		return "warn"
	case wallets.PaymentUnpaid:
		return "bad"
	default:
		return "muted"
	}
}

func getFlag(parts []string, flag string) string {
	for i, p := range parts {
		if p == flag && i+1 < len(parts) {
			return parts[i+1]
		}
	}
	return ""
}

func (m *model) refreshBalances() {
	if m.ledger == nil {
		return
	}
	bal := m.ledger.GetBalance(m.teamID)
	m.at = bal.AT
	m.mt = bal.MT
}

func (m model) View() string {
	if m.quitting {
		return "\n  Goodbye! See you in the arena.\n\n"
	}

	// Show username creation screen
	if m.needsUsername {
		return m.renderUsernameCreation()
	}

	// Show welcome screen
	if m.showWelcome {
		return m.renderWelcome()
	}

	// Styles
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(colorAccent)
	subtitleStyle := lipgloss.NewStyle().Foreground(colorMuted)
	chipStyle := lipgloss.NewStyle().Foreground(colorText).Background(lipgloss.Color("#0d1a12")).Padding(0, 1).MarginRight(1)
	chipLabelStyle := lipgloss.NewStyle().Bold(true).Foreground(colorAccent)
	chipValueStyle := lipgloss.NewStyle().Foreground(colorWarn)
	navStyle := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(colorBorder).Padding(1).Width(22)
	navItemStyle := lipgloss.NewStyle().Foreground(colorText).Padding(0, 1)
	navActiveStyle := navItemStyle.Bold(true).Foreground(colorAccent).Background(lipgloss.Color("#0d2818"))
	contentStyle := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(colorBorder).Padding(1)
	sideStyle := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(colorBorder).Padding(1).Width(36)
	headerStyle := lipgloss.NewStyle().Bold(true).Foreground(colorAccent2)
	mutedStyle := lipgloss.NewStyle().Foreground(colorMuted)
	okStyle := lipgloss.NewStyle().Foreground(colorAccent)
	warnStyle := lipgloss.NewStyle().Foreground(colorWarn)
	badStyle := lipgloss.NewStyle().Foreground(colorBad)
	inputBoxStyle := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(colorBorder).Padding(0, 1)

	// Format countdown
	mins := m.countdown / 60
	secs := m.countdown % 60
	countdownStr := fmt.Sprintf("%02d:%02d", mins, secs)

	// Animated spinner for phase countdown
	frames := []string{"◐", "◓", "◑", "◒"}
	frame := frames[int(time.Now().Unix())%len(frames)]

	var countdownStyle lipgloss.Style
	switch {
	case m.countdown <= 30:
		// Blink red in final 30s
		if time.Now().Unix()%2 == 0 {
			countdownStyle = lipgloss.NewStyle().Foreground(colorBad).Bold(true)
		} else {
			countdownStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#8b1e2d"))
		}
	case m.countdown <= 120:
		countdownStyle = lipgloss.NewStyle().Foreground(colorWarn)
	default:
		countdownStyle = lipgloss.NewStyle().Foreground(colorAccent)
	}

	// Phase badge
	phaseBadge := chipStyle.Render(chipLabelStyle.Render(frame+" "+strings.ToUpper(m.phase)) + "=" + countdownStyle.Render(countdownStr))

	// Header
	header := lipgloss.JoinHorizontal(lipgloss.Center,
		titleStyle.Render("■ LuckHack"),
		"  ",
		subtitleStyle.Render("// OPEN_ARENA"),
		"  ",
		mutedStyle.Render(fmt.Sprintf("epoch=%d/6 phase=", m.epoch)),
		warnStyle.Render(m.phase),
	)

	// Status chips
	chips := lipgloss.JoinHorizontal(lipgloss.Center,
		phaseBadge,
		chipStyle.Render(chipLabelStyle.Render("AT")+"="+fmt.Sprintf("%d", m.at)),
		chipStyle.Render(chipLabelStyle.Render("MT")+"="+fmt.Sprintf("%d", m.mt)),
		chipStyle.Render(chipLabelStyle.Render("GAS")+"="+fmt.Sprintf("%.3f", m.gas)),
		chipStyle.Render(chipLabelStyle.Render("SCORE")+"="+fmt.Sprintf("%d", m.score)),
		chipStyle.Render(chipLabelStyle.Render("PAYOUT")+"="+chipValueStyle.Render(m.payout)),
	)

	topBar := lipgloss.JoinVertical(lipgloss.Left, header, "", chips)

	// Navigation
	views := []struct {
		key  string
		name string
		v    view
	}{
		{"a", "arena", viewArena},
		{"f", "forecast", viewForecast},
		{"m", "market", viewMarket},
		{"b", "bounties", viewBounties},
		{"d", "duels", viewDuels},
		{"l", "leaderboard", viewLeaderboard},
		{"g", "logs", viewLogs},
		{"o", "onboarding", viewHelp},
		{"?", "help", viewHelp},
	}

	var navItems []string
	navItems = append(navItems, mutedStyle.Render("VIEWS"))
	navItems = append(navItems, "")
	for _, v := range views {
		style := navItemStyle
		if m.currentView == v.v {
			style = navActiveStyle
		}
		navItems = append(navItems, style.Render(fmt.Sprintf("[%s] %s", v.key, v.name)))
	}

	nav := navStyle.Render(strings.Join(navItems, "\n"))

	// Main content
	contentWidth := m.width - 64
	if contentWidth < 40 {
		contentWidth = 40
	}

	var content string
	switch m.currentView {
	case viewArena:
		content = m.renderArena(headerStyle, mutedStyle, okStyle)
	case viewForecast:
		content = m.renderForecast(headerStyle, mutedStyle, warnStyle, okStyle)
	case viewMarket:
		content = m.renderMarket(headerStyle, mutedStyle)
	case viewBounties:
		content = m.renderBounties(headerStyle, mutedStyle, okStyle)
	case viewDuels:
		content = m.renderDuels(headerStyle, mutedStyle)
	case viewLeaderboard:
		content = m.renderLeaderboard(headerStyle, mutedStyle, okStyle, warnStyle)
	case viewLogs:
		content = m.renderLogsView(headerStyle, mutedStyle, okStyle, warnStyle, badStyle)
	case viewOnboarding:
		content = m.renderOnboarding(headerStyle, mutedStyle, okStyle, warnStyle)
	case viewHelp:
		content = m.renderHelp(headerStyle, mutedStyle)
	}

	mainContent := contentStyle.Width(contentWidth).Render(content)

	// Side panel (output log) - show last 8 logs
	var logLines []string
	logLines = append(logLines, okStyle.Bold(true).Render("OUTPUT"))
	logLines = append(logLines, "")
	startIdx := 0
	if len(m.logs) > 8 {
		startIdx = len(m.logs) - 8
	}
	for _, l := range m.logs[startIdx:] {
		var style lipgloss.Style
		switch l.tone {
		case "ok":
			style = okStyle
		case "warn":
			style = warnStyle
		case "bad":
			style = badStyle
		default:
			style = mutedStyle
		}
		logLines = append(logLines, style.Render(fmt.Sprintf("[%s] %s", l.source, l.message)))
	}
	side := sideStyle.Render(strings.Join(logLines, "\n"))

	// Layout
	middle := lipgloss.JoinHorizontal(lipgloss.Top, nav, " ", mainContent, " ", side)

	// Input bar
	inputBar := inputBoxStyle.Width(m.width - 4).Render(m.input.View())

	// Suggestions display
	var suggestionsBar string
	if m.showSuggestions && len(m.suggestions) > 0 {
		suggestionStyle := lipgloss.NewStyle().Foreground(colorMuted).Background(lipgloss.Color("#0d1a12")).Padding(0, 1).MarginRight(1)
		selectedStyle := lipgloss.NewStyle().Foreground(colorAccent).Background(lipgloss.Color("#0d2818")).Padding(0, 1).MarginRight(1).Bold(true)

		var items []string
		maxDisplay := 8
		if len(m.suggestions) < maxDisplay {
			maxDisplay = len(m.suggestions)
		}

		for i := 0; i < maxDisplay; i++ {
			if i == m.suggestionIdx {
				items = append(items, selectedStyle.Render(m.suggestions[i]))
			} else {
				items = append(items, suggestionStyle.Render(m.suggestions[i]))
			}
		}

		hint := mutedStyle.Render(" [TAB: next] [↑↓: navigate] [Enter/Ctrl+Y: accept] [Esc: cancel]")
		suggestionsBar = lipgloss.JoinHorizontal(lipgloss.Left, items...) + hint
	}

	// Mode indicator
	modeStr := "NAV"
	if m.inputMode {
		modeStr = "CMD"
	}
	helpText := "[%s] Press ':' for commands, Esc for navigation, 'q' to quit"
	if m.showSuggestions {
		helpText = "[%s] TAB: autocomplete suggestions shown above"
	}
	modeIndicator := mutedStyle.Render(fmt.Sprintf(helpText, modeStr))

	// Build final view
	var parts []string
	parts = append(parts, "", topBar, "", middle, "")
	if suggestionsBar != "" {
		parts = append(parts, suggestionsBar)
	}
	parts = append(parts, inputBar, modeIndicator)

	return lipgloss.JoinVertical(lipgloss.Left, parts...)
}

func (m model) renderArena(header, muted, ok lipgloss.Style) string {
	var lines []string
	lines = append(lines, header.Render("ARENA"))
	lines = append(lines, muted.Render("Protocol map with fixed pools. Your share updates as you act."))
	lines = append(lines, "")

	for _, p := range m.protocols {
		nameStyle := lipgloss.NewStyle().Bold(true).Foreground(colorAccent2)
		lines = append(lines, fmt.Sprintf("%s %s",
			nameStyle.Render(fmt.Sprintf("%s/%s", p.cat, p.name)),
			muted.Render(fmt.Sprintf("sig=%s", p.sig)),
		))

		forecastStr := "not submitted"
		if p.forecast != nil {
			forecastStr = fmt.Sprintf("ev=%d sd=%d", p.forecast.ev, p.forecast.sd)
		}

		lines = append(lines, muted.Render(fmt.Sprintf(
			"  pool=%d • share=%.1f%% • forecast=%s",
			p.pool, p.share, forecastStr,
		)))
		lines = append(lines, "")
	}

	lines = append(lines, ok.Render("Commands: forecast submit, market bid, act"))

	return strings.Join(lines, "\n")
}

func (m model) renderForecast(header, muted, warn, ok lipgloss.Style) string {
	var lines []string
	lines = append(lines, header.Render("FORECAST"))
	lines = append(lines, muted.Render("Submit EV + uncertainty before acting. Calibration is rewarded."))
	lines = append(lines, "")
	lines = append(lines, fmt.Sprintf("%-15s %8s %8s %15s", "PROTOCOL", "EV", "SD", "STATUS"))
	lines = append(lines, muted.Render(strings.Repeat("─", 50)))

	for _, p := range m.protocols {
		var status string
		var ev, sd string = "—", "—"
		if p.forecast != nil {
			ev = fmt.Sprintf("%d", p.forecast.ev)
			sd = fmt.Sprintf("%d", p.forecast.sd)
			status = ok.Render("submitted")
		} else {
			status = warn.Render("missing")
		}
		lines = append(lines, fmt.Sprintf("%-15s %8s %8s %15s", p.name, ev, sd, status))
	}

	lines = append(lines, "")
	lines = append(lines, muted.Render("Example: forecast submit --protocol DriftSwap --ev 180 --sd 95"))

	return strings.Join(lines, "\n")
}

func (m model) renderMarket(header, muted lipgloss.Style) string {
	var lines []string
	lines = append(lines, header.Render("MARKET"))
	lines = append(lines, muted.Render("Sealed-bid auctions. MT only. Per-team caps."))
	lines = append(lines, "")
	lines = append(lines, fmt.Sprintf("%-20s %8s %10s %12s", "ITEM", "SUPPLY", "CAP", "INDICATIVE"))
	lines = append(lines, muted.Render(strings.Repeat("─", 55)))
	lines = append(lines, fmt.Sprintf("%-20s %8d %10s %12s", "OracleQuerySlot", 10, "1/team", "~18 MT"))
	lines = append(lines, fmt.Sprintf("%-20s %8d %10s %12s", "HighSignalHint", 20, "2/team", "~7 MT"))
	lines = append(lines, fmt.Sprintf("%-20s %8d %10s %12s", "SmallReplay", 5, "1/team", "~25 MT"))
	lines = append(lines, "")
	lines = append(lines, muted.Render(fmt.Sprintf("Your MT balance: %d", m.mt)))
	lines = append(lines, muted.Render("Example: market bid --item OracleQuerySlot --bid 18"))

	return strings.Join(lines, "\n")
}

func (m model) renderBounties(header, muted, ok lipgloss.Style) string {
	var lines []string
	lines = append(lines, header.Render("BOUNTIES"))
	lines = append(lines, muted.Render("Auto-verified tasks. No manual judging."))
	lines = append(lines, "")
	lines = append(lines, fmt.Sprintf("%-35s %12s %12s", "BOUNTY", "PAYOUT", "STATUS"))
	lines = append(lines, muted.Render(strings.Repeat("─", 62)))
	lines = append(lines, fmt.Sprintf("%-35s %12s %12s", "Calibration(epoch=3)", "250 MT", ok.Render("rank=#4")))
	lines = append(lines, fmt.Sprintf("%-35s %12s %12s", "Discovery(HopGate_snapshot)", "200 MT", "open"))
	lines = append(lines, fmt.Sprintf("%-35s %12s %12s", "Efficiency(Δscore/Δcost)", "150 MT", ok.Render("rank=#2")))

	return strings.Join(lines, "\n")
}

func (m model) renderDuels(header, muted lipgloss.Style) string {
	var lines []string
	lines = append(lines, header.Render("DUELS"))
	lines = append(lines, muted.Render("Matchmade sealed mini-episodes. Entry MT burned."))
	lines = append(lines, "")
	lines = append(lines, fmt.Sprintf("%-15s %10s %15s %15s", "QUEUE", "ENTRY", "POOL", "YOUR STATUS"))
	lines = append(lines, muted.Render(strings.Repeat("─", 58)))
	lines = append(lines, fmt.Sprintf("%-15s %10s %15s %15s", "StandardDuel", "10 MT", "300 MT/epoch", muted.Render("not queued")))
	lines = append(lines, "")
	lines = append(lines, muted.Render("Example: duels queue --entry 10"))

	return strings.Join(lines, "\n")
}

func (m model) renderLeaderboard(header, muted, ok, warn lipgloss.Style) string {
	var lines []string
	lines = append(lines, header.Render("LEADERBOARD"))
	lines = append(lines, muted.Render("Tie-breakers: ForecastScore → Cost → MT"))
	lines = append(lines, "")
	lines = append(lines, fmt.Sprintf("%3s  %-18s %10s %10s %8s %6s", "#", "TEAM", "COMBINED", "FORECAST", "COST", "RANK"))
	lines = append(lines, muted.Render(strings.Repeat("─", 70)))

	var rows []*storage.LeaderboardRow
	if pgStore != nil {
		if board := pgStore.Leaderboard(); board != nil {
			if top, err := board.Top(context.Background(), 10); err == nil && len(top) > 0 {
				rows = top
			}
		}
	}

	if len(rows) == 0 {
		combined := scoring.Combined(scoring.Card{
			ForecastScore: m.forecastScore,
			GameScore:     m.score,
			Cost:          m.cost,
			MT:            m.mt,
		})
		lines = append(lines, fmt.Sprintf("%3d  %-18s %10d %10s %8.3f %6s", 1, "BayesBandits", 5320, "+340", 0.021, warn.Render("#1")))
		lines = append(lines, fmt.Sprintf("%3d  %-18s %10d %10s %8.3f %6s", 2, "QuantGarden", 5118, "+268", 0.019, "#2"))
		lines = append(lines, ok.Render(fmt.Sprintf("%3d  %-18s %10d %10s %8.3f %6s", 3, "you", combined, fmt.Sprintf("+%d", m.forecastScore), m.cost, "#3")))
		lines = append(lines, fmt.Sprintf("%3d  %-18s %10d %10s %8.3f %6s", 4, "ProbPirates", 4750, "+195", 0.020, "#4"))
		lines = append(lines, fmt.Sprintf("%3d  %-18s %10d %10s %8.3f %6s", 5, "DataDragons", 4620, "+180", 0.017, "#5"))
		return strings.Join(lines, "\n")
	}

	for _, row := range rows {
		name := row.TeamName
		if name == "" {
			name = row.TeamID
		}
		line := fmt.Sprintf("%3d  %-18s %10d %10d %8.3f %6s",
			row.Rank, name, row.CombinedScore, row.ForecastScore, row.Cost, fmt.Sprintf("#%d", row.Rank))
		if row.TeamID == m.teamID {
			lines = append(lines, ok.Render(line))
		} else {
			lines = append(lines, line)
		}
	}

	return strings.Join(lines, "\n")
}

func (m model) renderLogsView(header, muted, ok, warn, bad lipgloss.Style) string {
	var lines []string
	lines = append(lines, header.Render("LOGS"))
	lines = append(lines, muted.Render("Append-only audit log."))
	lines = append(lines, "")
	lines = append(lines, fmt.Sprintf("%-10s %-8s %s", "TIME", "SOURCE", "MESSAGE"))
	lines = append(lines, muted.Render(strings.Repeat("─", 60)))

	for _, l := range m.logs {
		var style lipgloss.Style
		switch l.tone {
		case "ok":
			style = ok
		case "warn":
			style = warn
		case "bad":
			style = bad
		default:
			style = muted
		}
		lines = append(lines, fmt.Sprintf("%-10s %-8s %s", l.time, l.source, style.Render(l.message)))
	}

	lines = append(lines, "")
	lines = append(lines, muted.Render("Type 'clear' to clear logs"))

	return strings.Join(lines, "\n")
}

func (m model) renderOnboarding(header, muted, ok, warn lipgloss.Style) string {
	walletBound := false
	paymentVerified := false
	if walletRegistry != nil && m.teamID != "" {
		if _, err := walletRegistry.GetBinding(m.teamID); err == nil {
			walletBound = true
		}
		paymentVerified = walletRegistry.IsPaymentVerified(m.teamID)
	}

	steps := ui.DefaultOnboardingSteps(m.teamID, walletBound, paymentVerified, false)
	completed := 0
	for _, s := range steps {
		if s.Done {
			completed++
		}
	}

	var lines []string
	lines = append(lines, header.Render("ONBOARDING"))
	lines = append(lines, muted.Render(ui.OnboardingProgress(completed, len(steps))))
	lines = append(lines, "")

	for _, step := range steps {
		lines = append(lines, ui.FormatOnboardingStep(step))
	}

	lines = append(lines, "")
	lines = append(lines, muted.Render("Commands: wallet bind <addr> | payment quote | help | glossary <term>"))

	return strings.Join(lines, "\n")
}

func (m model) renderHelp(header, muted lipgloss.Style) string {
	var lines []string
	lines = append(lines, header.Render("HELP"))
	lines = append(lines, muted.Render("Hotkeys and commands."))
	lines = append(lines, "")
	lines = append(lines, "NAVIGATION (press Esc first to enter nav mode)")
	lines = append(lines, muted.Render("  [a] arena   [f] forecast   [m] market   [b] bounties"))
	lines = append(lines, muted.Render("  [d] duels   [l] leaderboard   [g] logs   [o] onboarding   [?] help"))
	lines = append(lines, muted.Render("  glossary <term> for definitions"))
	lines = append(lines, muted.Render("  [:] command input   [q] quit"))
	lines = append(lines, "")
	lines = append(lines, "AUTOCOMPLETE (in command input mode)")
	lines = append(lines, muted.Render("  [TAB] autocomplete commands, flags, and values"))
	lines = append(lines, muted.Render("  [↑↓] navigate suggestions   [Enter/Ctrl+Y] accept suggestion"))
	lines = append(lines, muted.Render("  [Esc] cancel suggestions"))
	lines = append(lines, "")
	lines = append(lines, "COMMANDS (type in input bar)")
	lines = append(lines, muted.Render("  forecast submit --protocol <name> --ev <int> --sd <int>"))
	lines = append(lines, muted.Render("  market bid --item <name> --bid <int>"))
	lines = append(lines, muted.Render("  act --protocol <name> --action <type> --amount <int>"))
	lines = append(lines, muted.Render("  duels queue --entry <int>"))
	lines = append(lines, muted.Render("  bounties list | bounties submit --id <bounty_id> --score <float> [--payload <data>]"))
	lines = append(lines, muted.Render("  team info  |  team list-keys  |  team add-key <key>"))
	lines = append(lines, muted.Render("  session info  |  session list  |  session logout  |  session extend"))
	lines = append(lines, muted.Render("  wallet info  |  wallet bind <address>  |  wallet verify  |  wallet history"))
	lines = append(lines, muted.Render("  payment quote | payment status | payment verify <team_id> | payment list-pending | payment report"))
	lines = append(lines, muted.Render("  ledger [info|export]"))
	lines = append(lines, muted.Render("  settle (simulate epoch)"))
	lines = append(lines, muted.Render("  view <name>  |  status  |  clear  |  help"))
	lines = append(lines, "")
	lines = append(lines, "SCORING")
	lines = append(lines, muted.Render("  CombinedScore = GameScore + β·ForecastScore"))
	lines = append(lines, muted.Render("  MT is not score; it's a tie-breaker"))

	return strings.Join(lines, "\n")
}

func (m model) renderUsernameCreation() string {
	accentStyle := lipgloss.NewStyle().Foreground(colorAccent).Bold(true)
	mutedStyle := lipgloss.NewStyle().Foreground(colorMuted)
	badStyle := lipgloss.NewStyle().Foreground(colorBad)
	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colorBorder).
		Padding(1, 3)

	var content strings.Builder
	content.WriteString("\n")
	content.WriteString(accentStyle.Render("  LUCKHACK"))
	content.WriteString("\n\n")
	content.WriteString(mutedStyle.Render("  You found the entrance. Choose a username to begin."))
	content.WriteString("\n\n")
	content.WriteString(mutedStyle.Render("  Rules: 3-32 characters, letters, numbers, underscores"))
	content.WriteString("\n\n")
	content.WriteString("  " + m.usernameInput.View())
	content.WriteString("\n")
	if m.usernameError != "" {
		content.WriteString("\n")
		content.WriteString("  " + badStyle.Render(m.usernameError))
		content.WriteString("\n")
	}
	content.WriteString("\n")
	content.WriteString(mutedStyle.Render("  Press Enter to confirm, Ctrl+C to quit"))
	content.WriteString("\n")

	return lipgloss.Place(
		m.width,
		m.height,
		lipgloss.Center,
		lipgloss.Center,
		boxStyle.Render(content.String()),
	)
}

func (m model) renderWelcome() string {
	// ASCII art logo
	logo := `
    ██╗     ██╗   ██╗ ██████╗██╗  ██╗██╗  ██╗ █████╗  ██████╗██╗  ██╗
    ██║     ██║   ██║██╔════╝██║ ██╔╝██║  ██║██╔══██╗██╔════╝██║ ██╔╝
    ██║     ██║   ██║██║     █████╔╝ ███████║███████║██║     █████╔╝
    ██║     ██║   ██║██║     ██╔═██╗ ██╔══██║██╔══██║██║     ██╔═██╗
    ███████╗╚██████╔╝╚██████╗██║  ██╗██║  ██║██║  ██║╚██████╗██║  ██╗
    ╚══════╝ ╚═════╝  ╚═════╝╚═╝  ╚═╝╚═╝  ╚═╝╚═╝  ╚═╝ ╚═════╝╚═╝  ╚═╝
`

	// Styles
	accentStyle := lipgloss.NewStyle().Foreground(colorAccent).Bold(true)
	accent2Style := lipgloss.NewStyle().Foreground(colorAccent2)
	mutedStyle := lipgloss.NewStyle().Foreground(colorMuted)
	warnStyle := lipgloss.NewStyle().Foreground(colorWarn)
	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colorBorder).
		Padding(1, 3)

	// Build content
	var content strings.Builder

	content.WriteString("\n")
	content.WriteString(accentStyle.Render(logo))
	content.WriteString("\n\n")
	content.WriteString(accent2Style.Render("              Create Your Own Luck. Hack the Odds."))
	content.WriteString("\n\n")
	content.WriteString(mutedStyle.Render("  ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"))
	content.WriteString("\n\n")
	content.WriteString(fmt.Sprintf("                     Welcome, %s\n", warnStyle.Render(m.teamName)))
	content.WriteString("\n")
	content.WriteString(mutedStyle.Render("          A real-time strategy game where forecasting meets action.\n"))
	content.WriteString(mutedStyle.Render("             Submit predictions. Execute strategies. Win prizes.\n"))
	content.WriteString("\n")
	content.WriteString(mutedStyle.Render(fmt.Sprintf("                           Team ID: %s\n", m.teamID)))
	content.WriteString("\n")
	content.WriteString(accentStyle.Render("                     SESSION CREDENTIALS\n"))
	content.WriteString(mutedStyle.Render(fmt.Sprintf("                Session ID: %s\n", m.sessionID)))
	content.WriteString(mutedStyle.Render(fmt.Sprintf("                Token: %s\n", m.sessionToken[:16]+"...")))
	content.WriteString(mutedStyle.Render("                (Use 'session info' for full token)\n"))
	content.WriteString("\n")
	content.WriteString(warnStyle.Render("                Session timeout: 30 minutes of inactivity\n"))
	content.WriteString("\n\n")
	content.WriteString(mutedStyle.Render("  ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"))
	content.WriteString("\n\n")
	content.WriteString(fmt.Sprintf("                    %s to enter the arena\n", accentStyle.Render("[ PRESS ENTER ]")))
	content.WriteString("\n")
	content.WriteString(mutedStyle.Render("                           [q] to quit"))
	content.WriteString("\n")

	// Center the box on screen
	centeredBox := lipgloss.Place(
		m.width,
		m.height,
		lipgloss.Center,
		lipgloss.Center,
		boxStyle.Render(content.String()),
	)

	return centeredBox
}
