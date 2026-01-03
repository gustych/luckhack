package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/log"
	"github.com/charmbracelet/ssh"
	"github.com/charmbracelet/wish"
	"github.com/charmbracelet/wish/bubbletea"
	"github.com/charmbracelet/wish/logging"
)

const (
	host = "0.0.0.0"
	port = "2222"
)

func main() {
	s, err := wish.NewServer(
		wish.WithAddress(net.JoinHostPort(host, port)),
		wish.WithHostKeyPath(".ssh/id_ed25519"),
		wish.WithMiddleware(
			bubbletea.Middleware(teaHandler),
			logging.Middleware(),
		),
		wish.WithPublicKeyAuth(func(ctx ssh.Context, key ssh.PublicKey) bool {
			// For prototype: accept all keys
			// In production: validate against registered team keys
			log.Info("Public key auth attempt", "user", ctx.User(), "key_type", key.Type())
			return true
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
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := s.Shutdown(ctx); err != nil && !errors.Is(err, ssh.ErrServerClosed) {
		log.Error("Could not stop server", "error", err)
	}
}

func teaHandler(s ssh.Session) (tea.Model, []tea.ProgramOption) {
	pty, _, _ := s.Pty()
	renderer := bubbletea.MakeRenderer(s)

	m := initialModel(pty.Window.Width, pty.Window.Height, renderer, s.User())
	return m, []tea.ProgramOption{tea.WithAltScreen()}
}

// Styles
var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#48ffa1")).
			MarginBottom(1)

	subtitleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#46d4ff"))

	infoStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#d0ffe3"))

	mutedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#6b7c71"))

	accentStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#48ffa1")).
			Bold(true)

	warnStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#ffd166"))

	borderStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#48ffa1")).
			Padding(1, 2)

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#6b7c71")).
			MarginTop(1)
)

type view int

const (
	viewOverview view = iota
	viewArena
	viewForecast
	viewMarket
	viewLeaderboard
)

type model struct {
	width       int
	height      int
	renderer    *lipgloss.Renderer
	user        string
	currentView view
	content     string
	quitting    bool
}

func initialModel(width, height int, renderer *lipgloss.Renderer, user string) model {
	return model{
		width:       width,
		height:      height,
		renderer:    renderer,
		user:        user,
		currentView: viewOverview,
		content:     overviewContent(),
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			m.quitting = true
			return m, tea.Quit
		case "o":
			m.currentView = viewOverview
			m.content = overviewContent()
		case "a":
			m.currentView = viewArena
			m.content = arenaContent()
		case "f":
			m.currentView = viewForecast
			m.content = forecastContent()
		case "m":
			m.currentView = viewMarket
			m.content = marketContent()
		case "l":
			m.currentView = viewLeaderboard
			m.content = leaderboardContent()
		}
	}

	return m, nil
}

func (m model) View() string {
	if m.quitting {
		return "\n  Goodbye! See you in the arena.\n\n"
	}

	header := titleStyle.Render("LuckHack Arena") + " " +
		subtitleStyle.Render("// Create Your Own Luck. Hack the Odds.")

	status := fmt.Sprintf(
		"%s %s  %s %s  %s %s  %s %s",
		accentStyle.Render("USER"),
		infoStyle.Render(m.user),
		accentStyle.Render("EPOCH"),
		warnStyle.Render("0/6"),
		accentStyle.Render("PHASE"),
		warnStyle.Render("CHECK-IN"),
		accentStyle.Render("PAYOUT"),
		warnStyle.Render("~$0"),
	)

	nav := m.renderNav()

	help := helpStyle.Render(
		"[o] overview  [a] arena  [f] forecast  [m] market  [l] leaderboard  [q] quit",
	)

	content := lipgloss.JoinVertical(lipgloss.Left,
		header,
		"",
		status,
		"",
		nav,
		"",
		borderStyle.Render(m.content),
		help,
	)

	return content
}

func (m model) renderNav() string {
	views := []struct {
		key  string
		name string
		v    view
	}{
		{"o", "overview", viewOverview},
		{"a", "arena", viewArena},
		{"f", "forecast", viewForecast},
		{"m", "market", viewMarket},
		{"l", "leaderboard", viewLeaderboard},
	}

	var items []string
	for _, v := range views {
		style := mutedStyle
		if m.currentView == v.v {
			style = accentStyle
		}
		items = append(items, style.Render(fmt.Sprintf("[%s] %s", v.key, v.name)))
	}

	return lipgloss.JoinHorizontal(lipgloss.Top, items...)
}

func overviewContent() string {
	return `
LUCKHACK OVERVIEW
═════════════════

Welcome to LuckHack, the SSH-only statistics tournament where you turn
"reward distribution luck" into expected value.

WHAT YOU DO:
  • Play a sandbox "reward distribution arena" with 8–10 protocols
  • Submit probabilistic forecasts (mean + uncertainty) before acting
  • Spend a strict budget to compete for shares of fixed reward pools
  • Everything is auto-scored and auditable

HOW IT WORKS:
  • Each epoch: FORECAST → ACTION → SETTLE
  • Proper scoring rewards calibration, not confidence theater
  • Fixed pools + live "if ended now" payout meter
  • Game mechanics: auctions, bounties, duels

GETTING STARTED:
  1. Press [a] to view the arena and active protocols
  2. Press [f] to submit your forecasts
  3. Press [m] to bid on capabilities in the auction house
  4. Press [l] to check the leaderboard
`
}

func arenaContent() string {
	return `
ARENA (OPEN_ARENA)
══════════════════

epoch=0/6  phase=CHECK-IN  time_remaining=23:59:00

PROTOCOLS (pool, your_share, EV ± sd, cost_spent)
─────────────────────────────────────────────────
  DriftSwap    pool=12,000  share=0.0%   EV: ---    cost: 0
  VaultLend    pool=18,000  share=0.0%   EV: ---    cost: 0
  HopGate      pool=9,000   share=0.0%   EV: ---    cost: 0
  MintPark     pool=11,000  share=0.0%   EV: ---    cost: 0
  LiquidCore   pool=15,000  share=0.0%   EV: ---    cost: 0
  BridgeNet    pool=8,000   share=0.0%   EV: ---    cost: 0

YOUR BUDGET
───────────
  Starting Budget: 1,000 units
  Spent: 0
  Remaining: 1,000

Commands:
  forecast submit --protocol <name> --ev <value> --sd <value>
  action spend --protocol <name> --amount <value>
`
}

func forecastContent() string {
	return `
FORECAST CHECKPOINT
═══════════════════

Submit your predictions BEFORE taking action.
Calibration is rewarded via proper scoring rules.

CURRENT FORECASTS:
──────────────────
  Protocol      EV      SD      Status
  ──────────────────────────────────────
  DriftSwap     ---     ---     ⚠ MISSING
  VaultLend     ---     ---     ⚠ MISSING
  HopGate       ---     ---     ⚠ MISSING
  MintPark      ---     ---     ⚠ MISSING
  LiquidCore    ---     ---     ⚠ MISSING
  BridgeNet     ---     ---     ⚠ MISSING

SCORING:
  • Brier Score / Log Score for calibration
  • Reward: underconfidence < optimal < overconfidence
  • Your ForecastScore contributes to tie-breakers

Command: forecast submit --protocol DriftSwap --ev 180 --sd 95
`
}

func marketContent() string {
	return `
AUCTION HOUSE (MT-only)
═══════════════════════

Sealed-bid, uniform-price auctions.
Per-team caps prevent whales.

AVAILABLE ITEMS:
────────────────
  Item                Supply   Cap       Indicative   Your Bid
  ────────────────────────────────────────────────────────────
  OracleQuerySlot        10    1/team       ~18 MT       —
  HighSignalHint         20    2/team       ~7 MT        —
  SmallReplay             5    1/team       ~25 MT       —
  ProtocolInsight        15    1/team       ~12 MT       —

YOUR MT BALANCE: 0 MT (earn via qualifiers + bounties)

Command: market bid --item OracleQuerySlot --bid 18
`
}

func leaderboardContent() string {
	return `
LEADERBOARD
═══════════

Tie-breakers: ForecastScore → Cost → MT remaining

  Rank   Team              Combined   Forecast   Cost    MT    Payout
  ────────────────────────────────────────────────────────────────────
    1    BayesBandits        5,320      +340    0.021    88   $15,000
    2    QuantGarden         5,118      +268    0.019   142   $10,000
    3    StatSquad           4,982      +222    0.018   120    $7,000
    4    ProbPirates         4,750      +195    0.022    95    $5,000
    5    DataDragons         4,620      +180    0.020   110    $4,000
   ...
   42    you                     0        0    0.000     0       $0

PRIZE POOL: $50,000
Your estimated payout if ended now: $0
`
}
